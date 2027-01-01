# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessProvider/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_provider" "wiki_pages" {
  name = "wiki-pages"
  non_human = {
    distinct          = "block"
    on_behalf         = "inherit"
    origins_per_month = 10
    unidentified      = "block"
  }
  priority = 0
}
