# Every argument the kind supports. From config-schemas examples/AccessAuthMethod/advanced.yaml.

resource "vulnesis_access_auth_method" "entra" {
  name         = "entra"
  display_name = "Acme account"
  oidc = {
    audiences     = ["api://access-broker"]
    client_id     = "99999999-8888-7777-6666-555555555555"
    client_secret = "entra-broker"
    groups_claim  = "groups"
    issuer        = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
    require_claims = {
      tid = "11111111-2222-3333-4444-555555555555"
    }
    scopes = ["email", "profile"]
  }
  type = "oidc"
}

resource "vulnesis_access_auth_method" "tailnet" {
  name = "tailnet"
  tailscale = {
    client_id     = "access-broker"
    client_secret = "tsidp-broker"
    issuer        = "https://idp.example-tailnet.ts.net"
    tailnet       = "acme.example"
  }
  type = "tailscale"
}

resource "vulnesis_access_auth_method" "office" {
  name = "office"
  cidr = {
    name   = "office"
    ranges = ["203.0.113.0/24", "2001:db8:12::/48"]
  }
  type = "cidr"
}

resource "vulnesis_access_auth_method" "build_jobs" {
  name = "build-jobs"
  header = {
    header  = "X-Build-Key"
    key     = "build-key"
    subject = "build"
  }
  type = "header"
}

resource "vulnesis_access_auth_method" "partner" {
  name = "partner"
  hmac = {
    key     = "partner-key"
    subject = "partner"
  }
  type = "hmac"
}

resource "vulnesis_access_auth_method" "okta" {
  name         = "okta"
  display_name = "Acme Okta"
  saml = {
    certificates      = ["MIICAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"]
    groups_attribute  = "groups"
    issuer            = "http://www.okta.com/exk1example"
    sign_in_url       = "https://acme.okta.example/app/access/exk1example/sso/saml"
    subject_attribute = "employeeId"
  }
  type = "saml"
}

resource "vulnesis_access_auth_method" "ssh" {
  name = "ssh"
  type = "ssh"
}

resource "vulnesis_access_auth_method" "nostr" {
  name = "nostr"
  type = "nostr"
}

resource "vulnesis_access_auth_method" "did" {
  name = "did"
  type = "did"
}

resource "vulnesis_access_auth_method" "sqrl" {
  name = "sqrl"
  type = "sqrl"
}

resource "vulnesis_access_auth_method" "bluesky" {
  name = "bluesky"
  bluesky = {
    server = "https://pds.acme.example"
  }
  type = "bluesky"
}

resource "vulnesis_access_auth_method" "signed_agents" {
  name = "signed-agents"
  type = "webBotAuth"
  web_bot_auth = {
    directories = ["https://agents.acme.example", "https://keys.example.com/agents/release-notes"]
  }
}
