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

resource "vulnesis_access_rule" "payroll_in_finance" {
  name     = "payroll-in-finance"
  effect   = "allow"
  programs = ["payroll-export"]
  reason   = "Finance exports the payroll on its own laptops"
  ringfence = {
    devices = {
      allow     = ["gpu"]
      deny      = ["camera"]
      otherwise = "deny"
    }
    memory = {
      allow     = ["executable"]
      deny      = ["trace"]
      otherwise = "deny"
    }
    network = {
      allow     = ["payroll.acme.example:443", "*.bank.example", "10.20.0.0/16", "[2001:db8::/32]:443"]
      deny      = ["10.20.0.1:22"]
      otherwise = "deny"
    }
    programs = {
      allow     = ["/usr/bin/gpg", "firefox"]
      deny      = ["/usr/bin/gpgconf"]
      otherwise = "deny"
    }
    read_files = {
      allow     = ["/opt/payroll/**", "~/Payroll/**"]
      deny      = ["~/Payroll/private/**"]
      otherwise = "deny"
    }
    sockets = {
      allow     = ["/run/user/*/wayland-*"]
      deny      = ["/run/docker.sock", "@secret", "dbus:org.freedesktop.secrets"]
      otherwise = "deny"
    }
    watch_only = false
    write_files = {
      allow     = ["~/Payroll/out/**"]
      deny      = ["~/Payroll/out/signed/**"]
      otherwise = "deny"
    }
  }
  who = {
    groups       = ["finance"]
    host_groups  = ["laptops"]
    host_methods = ["corp-certificate"]
    hosts        = ["ana-laptop"]
  }
}

resource "vulnesis_access_rule" "agents_read_issues" {
  name   = "agents-read-issues"
  effect = "allow"
  reason = "People and their agents read issues at GitHub, and so does the release notes agent"
  request = {
    hosts   = ["api.github.com"]
    methods = ["GET", "POST"]
    paths   = ["/repos/acme/**", "/graphql"]
  }
  secrets = ["GITHUB_TOKEN"]
  who = {
    groups = ["engineering"]
    kinds  = ["person", "agent"]
  }
}
