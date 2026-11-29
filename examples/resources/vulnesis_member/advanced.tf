# Every argument the kind supports. From config-schemas examples/Member/advanced.yaml.

resource "vulnesis_member" "alice" {
  name  = "alice"
  email = "alice@acme.com"
  role  = "owner"
  labels = {
    team = "security"
  }
  annotations = {
    ticket = "https://tracker.example.com/ACCESS-42"
  }
}

resource "vulnesis_member" "bob" {
  name  = "bob"
  email = "bob@acme.com"
  role  = "member"
}

resource "vulnesis_member" "carol" {
  name  = "carol"
  email = "carol@acme.com"
  role  = "developer"
}
