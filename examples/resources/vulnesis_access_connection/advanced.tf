# Every argument the kind supports. From config-schemas examples/AccessConnection/advanced.yaml.

resource "vulnesis_access_connection" "entra" {
  name         = "entra"
  direct       = "button"
  display_name = "Acme directory"
  distinct     = "block"
  entra = {
    client_id = "99999999-8888-7777-6666-555555555555"
    tenant_id = "11111111-2222-3333-4444-555555555555"
  }
  every_hours  = 6
  type         = "entra"
  unidentified = "block"
  vault_entry  = "entra-reader"
}

resource "vulnesis_access_connection" "google" {
  name = "google"
  google = {
    admin  = "it@acme.example"
    domain = "acme.example"
  }
  type        = "google"
  vault_entry = "google-reader"
}

resource "vulnesis_access_connection" "okta" {
  name = "okta"
  okta = {
    client_id = "0oa1example"
    domain    = "acme.okta.example"
  }
  type        = "okta"
  vault_entry = "okta-reader"
}

resource "vulnesis_access_connection" "github" {
  name = "github"
  github = {
    organization = "acme"
  }
  type         = "github"
  unidentified = "allow"
}

resource "vulnesis_access_connection" "aws" {
  name = "aws"
  aws = {
    account_id = "123456789012"
  }
  type = "aws"
}

resource "vulnesis_access_connection" "slack" {
  name = "slack"
  slack = {
    enterprise_id = "E0123ABCD"
  }
  type        = "slack"
  vault_entry = "slack-reader"
}
