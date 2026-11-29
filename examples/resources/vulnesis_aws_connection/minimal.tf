# Only the arguments the kind requires. From config-schemas examples/AwsConnection/minimal.yaml.

resource "vulnesis_aws_connection" "default" {
  region = "ap-southeast-2"
  sso = {
    start_url = "https://acme.awsapps.com/start"
  }
}
