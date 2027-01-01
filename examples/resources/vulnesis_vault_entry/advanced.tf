# Every argument the kind supports. From config-schemas examples/VaultEntry/advanced.yaml.

variable "anthropic_production_value" {
  type      = string
  sensitive = true
  ephemeral = true
}
variable "npm_token_value" {
  type      = string
  sensitive = true
  ephemeral = true
}
variable "openai_admin_value" {
  type      = string
  sensitive = true
  ephemeral = true
}
variable "github_token_value" {
  type      = string
  sensitive = true
  ephemeral = true
}
variable "every_way_value" {
  type      = string
  sensitive = true
  ephemeral = true
}

resource "vulnesis_vault_entry" "anthropic_production" {
  name       = "anthropic-production"
  entry_name = "Anthropic production"
  expires_at = "2027-06-30T00:00:00Z"
  grants = [
    {
      all     = true
      effect  = "allow"
      surface = "ai_firewall"
    },
    {
      effect  = "allow"
      ids     = ["3f1c2a9e-8b4d-4c7a-9e21-5d6f7a8b9c01", "7a2e4b6c-1d3f-4e5a-8b7c-9d0e1f2a3b4c"]
      surface = "pix_sandbox"
    },
  ]
  provider_slug    = "anthropic"
  type             = "provider_key"
  value_wo         = var.anthropic_production_value
  value_wo_version = 1
  labels = {
    team = "platform"
  }
  annotations = {
    ticket = "https://tracker.example.com/SEC-218"
  }
}

resource "vulnesis_vault_entry" "npm_token" {
  name       = "npm-token"
  entry_name = "NPM_TOKEN"
  grants = [
    {
      all     = true
      surface = "belai_host"
    },
    {
      effect  = "deny"
      ids     = ["0b1c2d3e-4f5a-4b6c-8d7e-9f0a1b2c3d4e"]
      surface = "belai_host"
    },
  ]
  type             = "env"
  value_wo         = var.npm_token_value
  value_wo_version = 1
}

resource "vulnesis_vault_entry" "openai_admin" {
  name             = "openai-admin"
  entry_name       = "OpenAI admin"
  provider_slug    = "openai"
  type             = "management"
  value_wo         = var.openai_admin_value
  value_wo_version = 1
}

resource "vulnesis_vault_entry" "github_token" {
  name       = "github-token"
  entry_name = "GITHUB_TOKEN"
  grants = [
    {
      all     = true
      surface = "secret_shield"
    },
  ]
  shield = {
    about   = "GitHub for the acme organisation. Issues, pull requests and code, by REST and GraphQL."
    closed  = ["/applications/**", "/app/installations/*/access_tokens"]
    hosts   = ["api.github.com"]
    methods = ["GET", "POST", "PATCH"]
    name    = "GITHUB_TOKEN"
    non_human = {
      distinct  = "readOnly"
      on_behalf = "inherit"
    }
    paths      = ["/repos/acme/**", "/graphql", "/mcp"]
    per_minute = 120
    reads = {
      graphql = ["/graphql"]
      mcp     = ["/mcp"]
      paths   = ["/markdown"]
      tools   = ["list_issues"]
    }
    ways = [
      {
        as = "bearer"
      },
      {
        as     = "header"
        name   = "Authorization"
        prefix = "token "
      },
    ]
  }
  type             = "env"
  value_wo         = var.github_token_value
  value_wo_version = 1
}

resource "vulnesis_vault_entry" "every_way" {
  name       = "every-way"
  entry_name = "EVERY_WAY"
  grants = [
    {
      all     = true
      surface = "secret_shield"
    },
  ]
  shield = {
    about = "Shows each way that a key can be added."
    hosts = ["api.acme.example"]
    name  = "EVERY_WAY"
    ways = [
      {
        as       = "basic"
        username = "sam@acme.example"
      },
      {
        as   = "query"
        name = "key"
      },
      {
        as = "path"
      },
      {
        as   = "cookie"
        name = "session"
      },
      {
        as = "body"
        at = "/auth/token"
      },
      {
        as        = "hmac"
        encoding  = "hex"
        hash      = "sha256"
        name      = "X-Signature"
        over      = "{time}.{body}"
        prefix    = "sha256="
        time_name = "X-Timestamp"
      },
      {
        access_key_id = "AKIAIOSFODNN7EXAMPLE"
        as            = "aws"
        region        = "ap-southeast-2"
        service       = "s3"
      },
      {
        alg = "RS256"
        as  = "jwt"
        claims = {
          iss = "12345"
        }
        key_id  = "main"
        minutes = 9
      },
      {
        as        = "oauth"
        audience  = "https://api.acme.example"
        client_id = "reports"
        grant     = "client_credentials"
        scope     = "reports.read"
        token_url = "https://idp.acme.example/oauth2/token"
      },
    ]
  }
  type             = "env"
  value_wo         = var.every_way_value
  value_wo_version = 1
}
