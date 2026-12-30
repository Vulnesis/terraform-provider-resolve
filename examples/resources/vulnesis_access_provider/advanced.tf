# Every argument the kind supports. From config-schemas examples/AccessProvider/advanced.yaml.

resource "vulnesis_access_provider" "wiki_api" {
  name = "wiki-api"
  credential = {
    as          = "header"
    name        = "X-Wiki-Token"
    prefix      = "token "
    vault_entry = "wiki-token"
  }
  display_name = "Wiki API"
  match = [
    {
      body_contains = "\"query\""
      headers = {
        accept = "application/json*"
      }
      host    = "*.acme.example"
      methods = ["GET", "POST"]
      path    = "/api/**"
      query = {
        version = "2"
      }
    },
    {
      when = "headers['content-type'].startsWith('application/graphql')"
    },
  ]
  priority = 10
}
