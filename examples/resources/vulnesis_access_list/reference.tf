# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessList/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_list" "known_bad" {
  name    = "known-bad"
  entries = ["192.0.2.66"]
  use     = "deny"
}
