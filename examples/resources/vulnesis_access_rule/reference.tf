# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessRule/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_rule" "everybody" {
  name   = "everybody"
  effect = "allow"
  who = {
    anonymous = false
  }
}
