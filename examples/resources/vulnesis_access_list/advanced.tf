# Every argument the kind supports. From config-schemas examples/AccessList/advanced.yaml.

resource "vulnesis_access_list" "offices" {
  name         = "offices"
  display_name = "Our offices"
  entries      = ["203.0.113.0/24", "2001:db8:12::/48", "partner.example"]
  use          = "rules"
}

resource "vulnesis_access_list" "attackers" {
  name = "attackers"
  feed = "blocklistde"
  use  = "deny"
}

resource "vulnesis_access_list" "payroll_from_the_office" {
  name    = "payroll-from-the-office"
  apps    = ["payroll"]
  entries = ["203.0.113.0/24"]
  use     = "allow"
}
