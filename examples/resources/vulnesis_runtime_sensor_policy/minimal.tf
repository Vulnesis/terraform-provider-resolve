# Only the arguments the kind requires. From config-schemas examples/RuntimeSensorPolicy/minimal.yaml.

resource "vulnesis_runtime_sensor_policy" "engineering_laptops" {
  name = "engineering-laptops"
}
