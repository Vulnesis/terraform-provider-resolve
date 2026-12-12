package provider

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
)

func TestIsLegacyMove(t *testing.T) {
	cases := []struct {
		addr, src, kind string
		want            bool
	}{
		{"registry.terraform.io/vulnetix/resolve", "vulnetix_log_source", "log_source", true},
		{"registry.opentofu.org/vulnetix/resolve", "vulnetix_log_source", "log_source", true},
		{"registry.terraform.io/vulnesis/resolve", "vulnetix_log_source", "log_source", true},
		{"registry.terraform.io/Vulnetix/Resolve", "vulnetix_log_source", "log_source", true},
		{"registry.terraform.io/vulnetix/resolve", "vulnetix_saved_search", "log_source", false},
		{"registry.terraform.io/hashicorp/aws", "vulnetix_log_source", "log_source", false},
		{"registry.terraform.io/notvulnetix/resolve", "vulnetix_log_source", "log_source", false},
		{"registry.terraform.io/vulnesis/resolve", "vulnesis_log_source", "log_source", false},
	}
	for _, c := range cases {
		if got := isLegacyMove(c.addr, c.src, c.kind); got != c.want {
			t.Errorf("isLegacyMove(%q, %q, %q) = %v, want %v", c.addr, c.src, c.kind, got, c.want)
		}
	}
}

func TestMoveRawStateToleratesSchemaDrift(t *testing.T) {
	typ := tftypes.Object{AttributeTypes: map[string]tftypes.Type{
		"id": tftypes.String, "name": tftypes.String, "label": tftypes.String,
	}}
	// An older version's state: no label, and an attribute this one dropped.
	raw := &tfprotov6.RawState{JSON: []byte(`{"id":"a","name":"a","dropped":"x"}`)}
	v, err := moveRawState(raw, typ)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]tftypes.Value
	if err := v.As(&m); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := m["name"].As(&name); err != nil || name != "a" {
		t.Errorf("name = %q (%v)", name, err)
	}
	if !m["label"].IsNull() {
		t.Errorf("label should be null, got %v", m["label"])
	}
}

// A vulnetix_widget created by the vulnetix/resolve (1.x) provider name moves to
// vulnesis_widget through a moved block: Terraform plans no create or delete,
// and nothing is written to the server.
func TestMovedFromVulnetixType(t *testing.T) {
	f, srv := newFakeAPI(t)
	// The test harness serves providers at registry.terraform.io/hashicorp/<name>.
	legacyProviders = append(legacyProviders, "hashicorp/vulnetix")
	t.Cleanup(func() { legacyProviders = legacyProviders[:len(legacyProviders)-1] })
	auth := `
  endpoint = "` + srv.URL + `/v1"
  api_key  = "` + fakeAPIKey + `" // nosec GOSEC-G101 -- fake credential in a test fixture
  org_id   = "` + fakeOrg + `"
`
	body := `{
  name             = "w1"
  color            = "red"
  size             = 3
  ratio            = 0.5
  enabled          = true
  tags             = ["a", "b"]
  env              = { REGION = "ap-southeast-2" }
  extra            = jsonencode({ b = 1, a = [true] })
  token_wo         = "s3cret"
  token_wo_version = 1
  rules = [
    { purl = "pkg:npm/left-pad", reason = "component_not_present" },
  ]
  nested = {
    deep_flag      = true
    within_30_days = "soon"
  }
}
`
	old := "provider \"vulnetix\" {" + auth + "}\nresource \"vulnetix_widget\" \"w\" " + body
	moved := "provider \"vulnesis\" {" + auth + "}\nmoved {\n  from = vulnetix_widget.w\n  to   = vulnesis_widget.w\n}\nresource \"vulnesis_widget\" \"w\" " + body
	factories := testFactories()
	factories["vulnetix"] = providerserver.NewProtocol6WithError(&vulnetixProvider{version: "test", kinds: allTestKinds(), typeName: "vulnetix"})
	var puts int
	resource.UnitTest(t, resource.TestCase{
		TerraformVersionChecks:   []tfversion.TerraformVersionCheck{tfversion.SkipBelow(tfversion.Version1_8_0)},
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config: old,
				Check: func(*terraform.State) error {
					puts = f.putCount()
					return nil
				},
			},
			{
				Config: moved,
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{
					plancheck.ExpectResourceAction("vulnesis_widget.w", plancheck.ResourceActionNoop),
				}},
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("vulnesis_widget.w", "id", "w1"),
					resource.TestCheckResourceAttr("vulnesis_widget.w", "rules.0.purl", "pkg:npm/left-pad"),
					func(*terraform.State) error {
						if n := f.putCount(); n != puts {
							return fmt.Errorf("the move wrote to the server: %d PUTs, want %d", n, puts)
						}
						return nil
					},
				),
			},
		},
	})
}
