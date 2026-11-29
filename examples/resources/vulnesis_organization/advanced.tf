# Every argument the kind supports. From config-schemas examples/Organization/advanced.yaml.

resource "vulnesis_organization" "default" {
  company_email_domains = ["acme.com", "acme.co.uk"]
  display_name          = "Acme Corporation"
  drift_protection      = true
  labels = {
    team = "platform"
  }
  annotations = {
    ticket = "https://tracker.example.com/ORG-12"
  }
}
