# Every argument the kind supports. From config-schemas examples/AccessApp/advanced.yaml.

resource "vulnesis_access_app" "wiki" {
  name         = "wiki"
  description  = "How we do things"
  display_name = "Wiki"
  enabled      = true
  first_visit_storage = {
    signedIn = "{\"token\":\"set by the broker\"}"
  }
  hosts               = ["wiki.acme.example"]
  methods             = ["vulnesis", "build-jobs"]
  providers           = ["wiki-api", "wiki-pages"]
  require_first_visit = true
  upstream = {
    slash_in_names = true
    url            = "https://wiki.internal.example"
    wait_seconds   = 10
  }
  labels = {
    team = "platform"
  }
}
