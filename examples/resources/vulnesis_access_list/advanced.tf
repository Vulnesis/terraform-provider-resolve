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

resource "vulnesis_access_list" "forbidden_tools" {
  name         = "forbidden-tools"
  display_name = "Forbidden tools"
  entries      = ["sha256:2c26b46b68ffc68ff99b453c1d30413413422d706483bfa0f98a5e886266e7ae", "package:deb/nmap", "app:flatpak/org.example.*", "signer:Example Games Ltd", "path:/home/*/Downloads/**"]
  use          = "deny"
}
