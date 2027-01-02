# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/PermissionSet/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_permission_set" "build_bots" {
  name = "build-bots"
}
