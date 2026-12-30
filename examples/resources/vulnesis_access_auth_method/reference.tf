# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessAuthMethod/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_auth_method" "vulnesis" {
  name = "vulnesis"
  type = "vulnesis"
}
