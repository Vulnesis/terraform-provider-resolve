---
page_title: "vulnesis_vault_entry Resource - vulnesis"
subcategory: ""
description: |-
  One secret in the tenant's vault: an AI provider key, an environment variable for Pix sandboxes and Belai hosts, or a provider management key, with the grants that say where it may be used. The value is encrypted with KMS before it is stored, is sent once by the client, and is never exported, shown in a plan or returned by any endpoint. No grant means no access, and inside one entry a deny beats an allow. Two active entries that fill the same slot (a provider for provider keys, a variable name for environment variables) may not cover the same subject: a plan that would create such an overlap is refused. Deleting the document revokes the entry: its value is destroyed and it covers nothing, and the vault keeps a stub with its history. Connector secrets (forge tokens, the Wiz client secret) are not VaultEntry documents: they are created through their integration kinds. Automatic rotation is set up in the console and an apply leaves it as it is.
  VaultEntry decides who can act for the tenant, so it can only be applied by an owner or admin of the organisation, and a role above the caller's own cannot be granted. A member is refused with HTTP 403.
  Manages the VaultEntry config kind through /config/objects/VaultEntry/{name}. Applies are recorded with the provider's manager, so a GitOps vulnetix config apply --prune leaves this object alone.
  Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as ApiSpecSource, RiskStrategy and VexSource) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as Organization). Some kinds wait on a person after they are applied (an invited Member, a Slack connection): status.phase says so, and Terraform does not wait.
---

# vulnesis_vault_entry (Resource)

One secret in the tenant's vault: an AI provider key, an environment variable for Pix sandboxes and Belai hosts, or a provider management key, with the grants that say where it may be used. The value is encrypted with KMS before it is stored, is sent once by the client, and is never exported, shown in a plan or returned by any endpoint. No grant means no access, and inside one entry a deny beats an allow. Two active entries that fill the same slot (a provider for provider keys, a variable name for environment variables) may not cover the same subject: a plan that would create such an overlap is refused. Deleting the document revokes the entry: its value is destroyed and it covers nothing, and the vault keeps a stub with its history. Connector secrets (forge tokens, the Wiz client secret) are not VaultEntry documents: they are created through their integration kinds. Automatic rotation is set up in the console and an apply leaves it as it is.

VaultEntry decides who can act for the tenant, so it can only be applied by an owner or admin of the organisation, and a role above the caller's own cannot be granted. A member is refused with HTTP 403.

Manages the `VaultEntry` config kind through `/config/objects/VaultEntry/{name}`. Applies are recorded with the provider's `manager`, so a GitOps `vulnetix config apply --prune` leaves this object alone.

Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as `ApiSpecSource`, `RiskStrategy` and `VexSource`) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as `Organization`). Some kinds wait on a person after they are applied (an invited `Member`, a Slack connection): `status.phase` says so, and Terraform does not wait.

## Example Usage

### Minimal

The arguments the kind requires, and nothing else.

```terraform
# Only the arguments the kind requires. From config-schemas examples/VaultEntry/minimal.yaml.

resource "vulnesis_vault_entry" "npm_token" {
  name       = "npm-token"
  entry_name = "NPM_TOKEN"
  type       = "env"
}
```

### Advanced

Every argument the kind supports. A secret is a write-only `*_wo` argument fed from an ephemeral variable, so it never reaches the plan or the state; change `*_wo_version` to send a new value.

```terraform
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
```

### Reference

Every argument that has a schema default, set to that default, plus the required arguments. Planned against a tenant it only sets values the tenant left unset. Every kind's reference file is also in [Vulnetix/platform-iac-examples](https://github.com/Vulnetix/platform-iac-examples), with the same document as YAML.

```terraform
# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/VaultEntry/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_vault_entry" "npm_token" {
  name       = "npm-token"
  entry_name = "NPM_TOKEN"
  type       = "env"
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `entry_name` (String) For env, the variable name: upper case letters, digits and underscore, starting with a letter or underscore. Names such as PATH, HOME and LD_PRELOAD, and names starting LD_, BELAI_, VULNESIS_, VULNETIX_, VX_, BASH_ or SSH_, are reserved and refused at plan. A variable's name cannot change: declare a new entry instead. For provider_key and management, the label the console shows: 1 to 64 letters, digits, spaces or . _ : / @ + -.
- `name` (String) The object's name (`metadata.name`), unique per kind within the tenant. Changing it replaces the object.
- `type` (String) provider_key: an AI provider's API key, handed to the AI Firewall gateway, Pix sandboxes and Belai hosts that hold a grant. env: an environment variable set in Pix sandboxes and on Belai hosts that hold a grant. management: a provider admin key that the vault uses to rotate provider keys; it is never granted to a surface. The type cannot change: declare a new entry instead. One of `provider_key`, `env`, `management`.

### Optional

> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.

- `annotations` (Map of String) Free key/value notes for people and tools (`metadata.annotations`), such as a ticket link.
- `expires_at` (String) When the value stops being handed out. Left out, it never expires. A new expiry must be at least a minute and at most 10 years away; an expired entry is refused with vault_key_expired rather than decrypted.
- `grants` (Attributes Set) Where the value may be used. Each grant names a surface and either every subject on it or a list of subject ids. Left out or empty, the entry is stored but nothing may use it. At most 12 grants. (see [below for nested schema](#nestedatt--grants))
- `labels` (Map of String) Free key/value labels (`metadata.labels`). Stored with the object, never interpreted by the server.
- `provider_slug` (String) The AI Firewall provider slug the key is for, a built-in provider or one of the tenant's AiProvider objects. Required for provider_key and management, and not allowed for env. The provider must exist and be enabled when the plan runs. It cannot change: declare a new entry instead.
- `shield` (Attributes) How agents may use the value through Secret Shield. They name it, and the Access Broker adds it to their request. They never get it. At least 8 characters are needed, so that it can be taken out of an answer. (see [below for nested schema](#nestedatt--shield))
- `value_wo` (String, Sensitive, [Write-only](https://developer.hashicorp.com/terraform/language/resources/ephemeral#write-only-arguments)) Where the client reads the secret value. Required when the entry is created; left out, the stored value is kept. Supplying the value the entry already holds is no change; a different value makes a new version and keeps the old one's fingerprint in the entry's history. An env value is at least 8 characters, so that it can be scrubbed from output reliably, and at most 4096; a key has no line breaks. Write-only: never stored in state. Needs Terraform 1.11 or later. Change `value_wo_version` to send a new value.
- `value_wo_version` (Number) Any number. Change it to send `value_wo` again; Terraform cannot see a write-only value change.

### Read-Only

- `id` (String) The object's name, the same as `name`.
- `status` (Attributes) What the server says about the object beyond its spec. (see [below for nested schema](#nestedatt--status))

<a id="nestedatt--grants"></a>
### Nested Schema for `grants`

Required:

- `surface` (String) pix_sandbox: Pix sandboxes, by their canonical sandbox id, which survives relaunches. belai_host: self-hosted Belai hosts, by host id. ai_firewall: AI Firewall callers, by the id of the principal that owns the Vulnetix API key making the request. secret_shield: Secret Shield, which adds the value to a request and never hands it over. It needs shield, and covers every subject: who may use the key is decided by AccessRules. One of `pix_sandbox`, `belai_host`, `ai_firewall`, `secret_shield`.

Optional:

- `all` (Boolean) true covers every subject on the surface, now and later. A grant is all or a list of ids, not both.
- `effect` (String) allow lets the subjects use the value; deny takes subjects away from an allow, and wins over it. One of `allow`, `deny`. Schema default: `allow`.
- `ids` (Set of String) The subjects covered, as UUIDs. 1 to 100 ids; duplicates are dropped and the list is kept sorted.


<a id="nestedatt--shield"></a>
### Nested Schema for `shield`

Required:

- `about` (String) What the key is for. Agents read this to choose, so write it for them.
- `hosts` (Set of String) The only hosts that the key goes to, exactly, with a port when it is not 443. Always over https, and never to an address inside a network.
- `name` (String) The name that agents use, such as GITHUB_TOKEN. No other entry may have it.
- `ways` (Attributes Set) How the key is added. An agent picks one of these and cannot change it. body puts the key into the text of a request: a service that stores the text then also stores the key. (see [below for nested schema](#nestedatt--shield--ways))

Optional:

- `closed` (Set of String) Paths that are never used, whatever a rule says: those that show a key or make a new one.
- `methods` (Set of String) The only HTTP methods. Left out: every method.
- `non_human` (Attributes) What kinds of agents may do with the key. One that cannot be identified never uses a key. (see [below for nested schema](#nestedatt--shield--non_human))
- `paths` (Set of String) The only paths. Left out: every path that is not closed.
- `per_minute` (Number) How many requests one caller may send in a minute. Schema default: `60`.
- `reads` (Attributes) Requests that only read although they are a POST, for callers who may only read. GET, HEAD and OPTIONS always count as reading, and every other POST as changing something. (see [below for nested schema](#nestedatt--shield--reads))

<a id="nestedatt--shield--ways"></a>
### Nested Schema for `shield.ways`

Optional:

- `access_key_id` (String) The access key id.
- `alg` (String) One of `RS256`, `ES256`, `HS256`.
- `as` (String) One of `bearer`, `basic`, `header`, `query`, `path`, `cookie`, `body`, `hmac`, `aws`, `jwt`, `oauth`.
- `at` (String) A JSON pointer such as /auth/token, or the name of a form field or part.
- `audience` (String) The audience.
- `claims` (Map of String) Claims beside iat and exp, such as iss.
- `client_id` (String) The client, or for jwt_bearer the issuer.
- `encoding` (String) One of `hex`, `base64`. Schema default: `hex`.
- `grant` (String) client_credentials: the key is the client secret. refresh_token: the key is the refresh token. jwt_bearer: the key signs, as for Google service accounts. One of `client_credentials`, `refresh_token`, `jwt_bearer`.
- `hash` (String) One of `sha256`, `sha512`, `sha1`. Schema default: `sha256`.
- `key_id` (String) The kid of the token.
- `minutes` (Number) How long it is good. Schema default: `9`.
- `name` (String) The header.
- `over` (String) What is signed: a text with {body}, {method}, {path} and {time}. Schema default: `{body}`.
- `prefix` (String) Text before the key, such as "token ".
- `region` (String) Left out: the agent says it.
- `scope` (String) Scopes with spaces between.
- `service` (String) Such as s3 or sts.
- `time_name` (String) A header that says the time, in seconds since 1970.
- `token_url` (String) Where the token is got.
- `username` (String) The name before the key.


<a id="nestedatt--shield--non_human"></a>
### Nested Schema for `shield.non_human`

Optional:

- `distinct` (String) One on its own, with an id of its own that was proven, such as a service account or an app registration. It also needs an AccessRule that names it or its kind. Once it is let through it counts as one identity. One of `block`, `readOnly`, `readWrite`. Schema default: `block`.
- `on_behalf` (String) One that acts for a person we can name. inherit: it may do what that person may do now, and never more. readOnly: of that, only what reads. It counts as the person. One of `inherit`, `readOnly`. Schema default: `inherit`.


<a id="nestedatt--shield--reads"></a>
### Nested Schema for `shield.reads`

Optional:

- `graphql` (Set of String) GraphQL addresses. The text of each request is read: only queries pass. A mutation, a subscription, a stored query and one that cannot be read do not.
- `mcp` (Set of String) Addresses of MCP servers. Listing and reading pass, and a tool only when it is in tools.
- `paths` (Set of String) Every POST here only reads, such as a search.
- `tools` (Set of String) Names of MCP tools that only read. What a server says of its own tools is not believed.



<a id="nestedatt--status"></a>
### Nested Schema for `status`

Read-Only:

- `authorization_url` (String) Where a person authorizes the object while the phase is `AwaitingAuthorization`.
- `extra` (Map of String) Other fields the kind reports, such as an invitation's expiry or a service account's principal. Structured values are JSON.
- `message` (String) Why the object is in its phase, when the server says.
- `object_uuid` (String) The object's id on the server.
- `once` (Map of String, Sensitive) Credentials the server shows only when it creates the object: a service account's `apiKey` and `secret`, a messaging connection's `signingSecret`, a log source's ingest token. They are kept in the state from the create, so keep the state encrypted. They cannot be read again: replace the object to get new ones.
- `phase` (String) `Applied` for most objects. `Pending` when the object waits on someone (an invited member who has not accepted), `AwaitingAuthorization` when a person has to authorize it in a browser at `authorization_url`. Terraform does not wait for either. `Unmanaged` means the object exists but no manager owns it.

## Import

Import an existing object by its name (`metadata.name`). The first read after an import fills in every field the server holds.

```shell
# Import an existing VaultEntry by its name (metadata.name).
terraform import vulnesis_vault_entry.npm_token npm-token
```
