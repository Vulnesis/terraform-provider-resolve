# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessApp/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_app" "wiki" {
  name                = "wiki"
  enabled             = true
  methods             = ["vulnesis"]
  require_first_visit = false
  upstream = {
    url = "https://wiki.internal.example"
  }
}
