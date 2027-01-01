# Every argument the kind supports. From config-schemas examples/AccessIdentity/advanced.yaml.

resource "vulnesis_access_identity" "sam" {
  name   = "sam"
  groups = ["operators"]
  links = [
    {
      public_key = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
      type       = "wireguard"
    },
    {
      issuer  = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
      subject = "q1w2e3r4t5"
      type    = "oidc"
    },
    {
      email  = "sam@acme.example"
      issuer = "https://idp.example-tailnet.ts.net"
      type   = "oidc"
    },
  ]
  member = "sam@acme.example"
}

resource "vulnesis_access_identity" "build" {
  name = "build"
  links = [
    {
      subject = "build"
      type    = "custom"
    },
  ]
  service_account = "build"
}

resource "vulnesis_access_identity" "kim" {
  name = "kim"
  links = [
    {
      issuer  = "http://www.okta.com/exk1example"
      subject = "kim@acme.example"
      type    = "saml"
    },
    {
      public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA kim@laptop"
      type       = "ssh"
    },
    {
      public_key = "npub180cvv07tjdrrgpa0j7j7tmnyl2yr6yr7l8j4s3evf6u64th6gkwsyjh6w6"
      type       = "nostr"
    },
    {
      public_key = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
      type       = "sqrl"
    },
    {
      subject = "did:plc:abcdefghijklmnopqrstuvwx"
      type    = "bluesky"
    },
    {
      subject = "did:web:kim.example"
      type    = "did"
    },
  ]
  member = "kim@acme.example"
}

resource "vulnesis_access_identity" "release_notes_agent" {
  name = "release-notes-agent"
  links = [
    {
      issuer  = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
      subject = "77777777-aaaa-bbbb-cccc-dddddddddddd"
      type    = "oidc"
    },
    {
      issuer  = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
      subject = "66666666-aaaa-bbbb-cccc-dddddddddddd"
      type    = "actor"
    },
    {
      issuer  = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
      subject = "66666666-aaaa-bbbb-cccc-dddddddddddd"
      type    = "client"
    },
    {
      issuer = "https://agents.acme.example"
      type   = "webBotAuth"
    },
  ]
  non_human = {
    expires_at   = "2027-06-30T00:00:00Z"
    kind         = "agent"
    owners       = ["sam@acme.example"]
    purpose      = "Writes the release notes from merged pull requests"
    review_every = 90
  }
}
