# Only the arguments the kind requires. From config-schemas examples/AccessApp/minimal.yaml.

resource "vulnesis_access_app" "wiki" {
  name    = "wiki"
  methods = ["vulnesis"]
  upstream = {
    url = "https://wiki.internal.example"
  }
}
