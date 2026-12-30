# Every argument the kind supports. From config-schemas examples/AccessRule/advanced.yaml.

resource "vulnesis_access_rule" "wiki_editors" {
  name = "wiki-editors"
  apps = ["wiki"]
  claims = [
    {
      any_of = jsonencode(["11111111-2222-3333-4444-555555555555"])
      claim  = "tid"
    },
    {
      claim = "/department"
      like  = ["Platform*"]
    },
    {
      claim = "scp"
      words = ["wiki.write"]
    },
    {
      claim   = "act"
      present = false
    },
  ]
  effect     = "allow"
  expires_at = "2027-06-30T00:00:00Z"
  reason     = "The platform team edits the wiki, from the office or the VPN"
  request = {
    hosts   = ["wiki.acme.example"]
    methods = ["GET", "POST", "PUT"]
    paths   = ["/pages/**", "/api/pages/*"]
  }
  source = {
    asns        = [64500]
    cidrs       = ["203.0.113.0/24"]
    countries   = ["AU", "NZ"]
    lists       = ["offices"]
    user_agents = ["Mozilla/*"]
  }
  when = "now.getHours('Australia/Sydney') >= 7 && !path.glob('/pages/legal/**')"
  who = {
    anonymous  = false
    emails     = ["*@acme.example"]
    groups     = ["operators"]
    identities = ["sam"]
    methods    = ["entra"]
    roles      = ["owner", "developer"]
  }
}
