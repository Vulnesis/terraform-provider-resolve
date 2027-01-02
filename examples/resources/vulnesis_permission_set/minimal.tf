# Only the arguments the kind requires. From config-schemas examples/PermissionSet/minimal.yaml.

resource "vulnesis_permission_set" "build_bots" {
  name = "build-bots"
}
