# Only the arguments the kind requires. From config-schemas examples/AccessConnection/minimal.yaml.

resource "vulnesis_access_connection" "github" {
  name = "github"
  github = {
    organization = "acme"
  }
  type = "github"
}
