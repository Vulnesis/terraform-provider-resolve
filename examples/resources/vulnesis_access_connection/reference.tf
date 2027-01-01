# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessConnection/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_connection" "github" {
  name        = "github"
  direct      = "show"
  distinct    = "block"
  every_hours = 24
  github = {
    organization = "acme"
  }
  type         = "github"
  unidentified = "block"
}
