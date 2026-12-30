# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessProvider/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_provider" "wiki_pages" {
  name     = "wiki-pages"
  priority = 0
}
