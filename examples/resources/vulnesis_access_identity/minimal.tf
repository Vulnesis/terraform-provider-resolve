# Only the arguments the kind requires. From config-schemas examples/AccessIdentity/minimal.yaml.

resource "vulnesis_access_identity" "sam" {
  name   = "sam"
  member = "sam@acme.example"
}
