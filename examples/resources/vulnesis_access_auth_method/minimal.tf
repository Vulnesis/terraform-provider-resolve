# Only the arguments the kind requires. From config-schemas examples/AccessAuthMethod/minimal.yaml.

resource "vulnesis_access_auth_method" "vulnesis" {
  name = "vulnesis"
  type = "vulnesis"
}
