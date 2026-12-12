package provider

import (
	"context"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/config"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

// The generated examples (examples/resources/vulnesis_<kind>) drive a full
// lifecycle for every served kind, against the fake API in unit tests and
// against a real tenant in the acceptance tests (acceptance_test.go):
//
//  1. create from minimal.tf;
//  2. update to advanced.tf (every argument, secrets included);
//  3. import every object advanced.tf declares and compare with state;
//  4. destroy.
//
// Throughout, no write-only secret may reach the state.

var (
	reResource = regexp.MustCompile(`(?m)^resource "([a-z0-9_]+)" "([a-z0-9_]+)" \{`)
	reVariable = regexp.MustCompile(`(?m)^variable "([a-z0-9_]+)" \{`)
	reName     = regexp.MustCompile(`(?m)^  name\s+= "([^"]+)"`)
	reWO       = regexp.MustCompile(`(?m)^\s+([a-z0-9_]+_wo) `)
)

// example is one generated example file.
type example struct {
	hcl string
	// addrs are the resource addresses, names the object names, in order.
	addrs, names []string
	vars         []string
	// writeOnly are the *_wo arguments it sets.
	writeOnly []string
}

func loadExample(t *testing.T, k kindSpec, variant string) example {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "examples", "resources", "vulnesis_"+k.TypeName, variant+".tf")) // nosec GOSEC-G304 -- test reads a checked-in fixture or a file it generated
	if err != nil {
		t.Fatalf("%s: %v (run go generate ./...)", k.Kind, err)
	}
	e := example{hcl: string(b)}
	blocks := reResource.FindAllStringSubmatchIndex(e.hcl, -1)
	for i, m := range blocks {
		e.addrs = append(e.addrs, e.hcl[m[2]:m[3]]+"."+e.hcl[m[4]:m[5]])
		end := len(e.hcl)
		if rest := blocks[i+1:]; len(rest) > 0 {
			end = rest[0][0]
		}
		name := "default"
		if n := reName.FindStringSubmatch(e.hcl[m[0]:end]); n != nil {
			name = n[1]
		}
		e.names = append(e.names, name)
	}
	for _, m := range reVariable.FindAllStringSubmatch(e.hcl, -1) {
		e.vars = append(e.vars, m[1])
	}
	for _, m := range reWO.FindAllStringSubmatch(e.hcl, -1) {
		e.writeOnly = append(e.writeOnly, m[1])
	}
	if len(e.addrs) == 0 {
		t.Fatalf("%s %s.tf declares no resource", k.Kind, variant)
	}
	return e
}

// secretValue is what a test feeds an example's secret variable.
func secretValue(v string) string { return "s3cret-" + v }

func exampleVars(es ...example) config.Variables {
	out := config.Variables{}
	for _, e := range es {
		for _, v := range e.vars {
			out[v] = config.StringVariable(secretValue(v))
		}
	}
	return out
}

// noSecretsInState fails if any secret value, or any *_wo attribute, is in
// the state.
func noSecretsInState(es ...example) resource.TestCheckFunc {
	return func(s *terraform.State) error {
		for _, m := range s.Modules {
			for addr, r := range m.Resources {
				for k, v := range r.Primary.Attributes {
					if strings.HasSuffix(k, "_wo") && v != "" {
						return fmt.Errorf("%s: write-only %s is in state", addr, k)
					}
					for _, e := range es {
						for _, sv := range e.vars {
							if strings.Contains(v, secretValue(sv)) {
								return fmt.Errorf("%s: %s holds the secret %s", addr, k, sv)
							}
						}
					}
				}
			}
		}
		return nil
	}
}

// exampleSteps is the lifecycle for one kind. providerHCL configures the
// provider; check, when set, runs after the advanced apply.
func exampleSteps(t *testing.T, k kindSpec, providerHCL string, check resource.TestCheckFunc) []resource.TestStep {
	minimal, advanced := loadExample(t, k, "minimal"), loadExample(t, k, "advanced")
	advChecks := []resource.TestCheckFunc{noSecretsInState(advanced)}
	for i, addr := range advanced.addrs {
		advChecks = append(advChecks, resource.TestCheckResourceAttr(addr, "id", advanced.names[i]))
	}
	// What the advanced step left in state, for the import steps to compare with.
	applied := map[string]map[string]string{}
	advChecks = append(advChecks, func(s *terraform.State) error {
		for _, addr := range advanced.addrs {
			rs, ok := s.RootModule().Resources[addr]
			if !ok || rs.Primary == nil {
				return fmt.Errorf("%s is not in state", addr)
			}
			applied[addr] = maps.Clone(rs.Primary.Attributes)
		}
		return nil
	})
	defaults := defaultPaths(k.Fields, nil)
	if check != nil {
		advChecks = append(advChecks, check)
	}
	steps := []resource.TestStep{
		{
			Config:          providerHCL + minimal.hcl,
			ConfigVariables: exampleVars(minimal),
			Check: resource.ComposeAggregateTestCheckFunc(
				noSecretsInState(minimal),
				resource.TestCheckResourceAttr(minimal.addrs[0], "id", minimal.names[0]),
			),
		},
		{
			Config:          providerHCL + advanced.hcl,
			ConfigVariables: exampleVars(advanced),
			Check:           resource.ComposeAggregateTestCheckFunc(advChecks...),
		},
	}
	for i, addr := range advanced.addrs {
		// status is what the server said at apply time (the once map, the
		// authorization URL); an import cannot know it.
		ignore := []string{"status"}
		// A write-only argument and its version are not in the server's answer, so
		// an import does not know them, nested or not.
		ignore = append(ignore, writeOnlyPaths(k.Fields, "")...)
		name := advanced.names[i]
		steps = append(steps, resource.TestStep{
			Config:          providerHCL + advanced.hcl,
			ConfigVariables: exampleVars(advanced),
			ResourceName:    addr,
			ImportState:     true,
			ImportStateId:   name,
			// Not ImportStateVerify: an import reads a schema default as unset
			// (fromSpec), and advanced.tf writes some defaults out, so the two
			// are compared with defaults allowed to be absent on either side.
			ImportStateCheck: func(states []*terraform.InstanceState) error {
				for _, st := range states {
					if st.ID != name {
						continue
					}
					want := flatForImport(applied[addr], ignore, defaults)
					got := flatForImport(st.Attributes, ignore, defaults)
					if !maps.EqualFunc(want, got, slices.Equal[[]string]) {
						return fmt.Errorf("import of %s differs from state:\n%s", name, flatDiff(want, got))
					}
					return nil
				}
				return fmt.Errorf("no imported object has id %q", name)
			},
		})
	}
	return steps
}

// Every served kind's examples apply, update, import and destroy against
// the fake API, and the secrets they set are sent but never stored.
func TestExamplesLifecycle(t *testing.T) {
	for _, k := range generatedKinds {
		t.Run(k.Kind, func(t *testing.T) {
			f, srv := newFakeAPI(t)
			advanced := loadExample(t, k, "advanced")
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testFactories(),
				CheckDestroy: func(*terraform.State) error {
					for key := range f.objects {
						if strings.HasPrefix(key, k.Kind+"/") {
							return fmt.Errorf("%s left after destroy", key)
						}
					}
					return nil
				},
				Steps: exampleSteps(t, k, providerBlock(srv.URL), func(*terraform.State) error {
					// Every secret the advanced example sets reached the
					// server once.
					for _, v := range advanced.vars {
						sent := false
						for _, put := range f.puts {
							if strings.Contains(fmt.Sprint(put), secretValue(v)) {
								sent = true
							}
						}
						if !sent {
							return fmt.Errorf("secret %s was never sent", v)
						}
					}
					return nil
				}),
			})
		})
	}
}

// writeOnlyPaths lists the state paths of every write-only argument and its
// version, in the nested attributes too (oauth.client_secret_wo_version).
func writeOnlyPaths(fields []field, prefix string) []string {
	var out []string
	for _, f := range fields {
		switch {
		case f.WriteOnly || f.Local:
			out = append(out, prefix+f.Attr)
		case len(f.Children) > 0 && f.Kind == fieldObject:
			out = append(out, writeOnlyPaths(f.Children, prefix+f.Attr+".")...)
		}
	}
	return out
}

// reference.tf adds every schema default to the minimal example under the
// same object. Applied over an object created from minimal.tf, it may only
// update that object in place, never replace or delete it, and once applied
// it plans clean (the framework checks the plan after every apply step).
func TestReferenceExamples(t *testing.T) {
	for _, k := range generatedKinds {
		t.Run(k.Kind, func(t *testing.T) {
			_, srv := newFakeAPI(t)
			minimal, ref := loadExample(t, k, "minimal"), loadExample(t, k, "reference")
			if len(ref.addrs) == 0 || ref.addrs[0] != minimal.addrs[0] {
				t.Fatalf("reference.tf must declare the minimal example's object first: %v vs %v", ref.addrs, minimal.addrs)
			}
			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testFactories(),
				Steps: []resource.TestStep{
					{Config: providerBlock(srv.URL) + minimal.hcl, ConfigVariables: exampleVars(minimal)},
					{
						Config:          providerBlock(srv.URL) + ref.hcl,
						ConfigVariables: exampleVars(ref),
						ConfigPlanChecks: resource.ConfigPlanChecks{
							PreApply: []plancheck.PlanCheck{
								updateOrNoop{ref.addrs[0]},
							},
						},
						Check: resource.TestCheckResourceAttr(ref.addrs[0], "id", ref.names[0]),
					},
				},
			})
		})
	}
}

// updateOrNoop fails a plan that replaces or deletes the object: a kind with
// no defaults plans nothing, one with defaults updates in place.
type updateOrNoop struct{ addr string }

func (c updateOrNoop) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	for _, rc := range req.Plan.ResourceChanges {
		if rc.Address != c.addr {
			continue
		}
		if !rc.Change.Actions.Update() && !rc.Change.Actions.NoOp() {
			resp.Error = fmt.Errorf("%s: expected update or no-op, got %v", c.addr, rc.Change.Actions)
		}
		return
	}
	resp.Error = fmt.Errorf("%s is not in the plan", c.addr)
}
