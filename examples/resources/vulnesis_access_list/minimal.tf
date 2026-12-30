# Only the arguments the kind requires. From config-schemas examples/AccessList/minimal.yaml.

resource "vulnesis_access_list" "known_bad" {
  name    = "known-bad"
  entries = ["192.0.2.66"]
  use     = "deny"
}
