# Every argument the kind supports. From config-schemas examples/PermissionSet/advanced.yaml.

resource "vulnesis_permission_set" "build_bots" {
  name         = "build-bots"
  description  = "The release pipeline and the people who look after it."
  display_name = "Build bots"
  members      = ["jordan@acme.example", "ci-release", "ci-scanner"]
  messaging    = "security-slack"
  package_firewall = {
    block = {
      active     = true
      bad_actors = true
      eol        = true
      kev        = true
      malware    = true
      poc        = true
      weaponized = true
    }
    cooldown_days = 7
    ecosystems = {
      npm = {
        mode = "allowlist_only"
      }
      pypi = {
        mode = "warn"
      }
    }
    mirrors = [
      {
        active    = true
        ecosystem = "npm"
        priority  = 0
        url       = "https://npm.acme.example"
      },
    ]
    mode = "enforce"
    thresholds = {
      cess = 7
      cvss = 7
      epss = 0.3
    }
    version_lag = 5
  }
  support = "jordan@acme.example"
  labels = {
    team = "platform-security"
  }
  annotations = {
    ticket = "https://jira.example.com/browse/SEC-2290"
  }
}
