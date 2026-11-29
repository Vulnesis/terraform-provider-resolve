package provider

import (
	"context"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// The provider was published as vulnetix/resolve with vulnetix_* resource
// types (1.x); it is now vulnesis/resolve with vulnesis_* types, from 0.0.1. A
// `moved` block from a vulnetix_<kind> resource to the vulnesis_<kind> of the
// same kind carries the state over (Terraform 1.8+, OpenTofu 1.9+), so a
// config is renamed without destroying and recreating anything.
const legacyTypePrefix = "vulnetix_"

// legacyProviders are the addresses a moved resource may come from: the old
// namespace, and this one (after `terraform state replace-provider`).
var legacyProviders = []string{"vulnetix/resolve", "vulnesis/resolve"}

var _ resource.ResourceWithMoveState = (*kindResource)(nil)

// MoveState accepts the same kind's state from the old type name. The state is
// read as raw JSON against this version's schema: attributes an older version
// had and this one dropped are ignored, and ones it lacks are null until the
// next refresh fills them from the server.
func (r *kindResource) MoveState(context.Context) []resource.StateMover {
	return []resource.StateMover{{StateMover: func(ctx context.Context, req resource.MoveStateRequest, resp *resource.MoveStateResponse) {
		if !isLegacyMove(req.SourceProviderAddress, req.SourceTypeName, r.spec.TypeName) || req.SourceRawState == nil {
			return // not ours: the framework reports that no mover took it
		}
		typ := resp.TargetState.Schema.Type().TerraformType(ctx)
		v, err := moveRawState(req.SourceRawState, typ)
		if err != nil {
			resp.Diagnostics.AddError("Could not move "+req.SourceTypeName+" state", err.Error())
			return
		}
		resp.TargetState.Raw = v
	}}}
}

// isLegacyMove reports whether a move comes from the old type name of this
// kind, from either provider address. Case-insensitive on the address, which
// Terraform reports in full (registry.terraform.io/vulnetix/resolve).
func isLegacyMove(providerAddr, sourceType, kindType string) bool {
	if sourceType != legacyTypePrefix+kindType {
		return false
	}
	a := strings.ToLower(providerAddr)
	for _, p := range legacyProviders {
		if a == p || strings.HasSuffix(a, "/"+p) {
			return true
		}
	}
	return false
}

func moveRawState(raw *tfprotov6.RawState, typ tftypes.Type) (tftypes.Value, error) {
	return raw.UnmarshalWithOpts(typ, tfprotov6.UnmarshalOpts{ValueFromJSONOpts: tftypes.ValueFromJSONOpts{IgnoreUndefinedAttributes: true}})
}
