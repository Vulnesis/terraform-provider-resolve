# Only the arguments the kind requires. From config-schemas examples/AccessRule/minimal.yaml.

resource "vulnesis_access_rule" "everybody" {
  name   = "everybody"
  effect = "allow"
}
