---
page_title: "vulnesis_access_connection Resource - vulnesis"
subcategory: ""
description: |-
  A read of the service accounts, apps and tokens that exist at a SaaS provider, so that the ones that go around the Access Broker are seen. What is only found here costs nothing.
  An object of this kind can reference VaultEntry objects. Reference those resources' attributes, or add depends_on, so Terraform applies them first.
  Manages the AccessConnection config kind through /config/objects/AccessConnection/{name}. Applies are recorded with the provider's manager, so a GitOps vulnetix config apply --prune leaves this object alone.
  Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as ApiSpecSource, RiskStrategy and VexSource) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as Organization). Some kinds wait on a person after they are applied (an invited Member, a Slack connection): status.phase says so, and Terraform does not wait.
---

# vulnesis_access_connection (Resource)

A read of the service accounts, apps and tokens that exist at a SaaS provider, so that the ones that go around the Access Broker are seen. What is only found here costs nothing.

An object of this kind can reference `VaultEntry` objects. Reference those resources' attributes, or add `depends_on`, so Terraform applies them first.

Manages the `AccessConnection` config kind through `/config/objects/AccessConnection/{name}`. Applies are recorded with the provider's `manager`, so a GitOps `vulnetix config apply --prune` leaves this object alone.

Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as `ApiSpecSource`, `RiskStrategy` and `VexSource`) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as `Organization`). Some kinds wait on a person after they are applied (an invited `Member`, a Slack connection): `status.phase` says so, and Terraform does not wait.

## Example Usage

### Minimal

The arguments the kind requires, and nothing else.

```terraform
# Only the arguments the kind requires. From config-schemas examples/AccessConnection/minimal.yaml.

resource "vulnesis_access_connection" "github" {
  name = "github"
  github = {
    organization = "acme"
  }
  type = "github"
}
```

### Advanced

Every argument the kind supports. A secret is a write-only `*_wo` argument fed from an ephemeral variable, so it never reaches the plan or the state; change `*_wo_version` to send a new value.

```terraform
# Every argument the kind supports. From config-schemas examples/AccessConnection/advanced.yaml.

resource "vulnesis_access_connection" "entra" {
  name         = "entra"
  direct       = "button"
  display_name = "Acme directory"
  distinct     = "block"
  entra = {
    client_id = "99999999-8888-7777-6666-555555555555"
    tenant_id = "11111111-2222-3333-4444-555555555555"
  }
  every_hours  = 6
  type         = "entra"
  unidentified = "block"
  vault_entry  = "entra-reader"
}

resource "vulnesis_access_connection" "google" {
  name = "google"
  google = {
    admin  = "it@acme.example"
    domain = "acme.example"
  }
  type        = "google"
  vault_entry = "google-reader"
}

resource "vulnesis_access_connection" "okta" {
  name = "okta"
  okta = {
    client_id = "0oa1example"
    domain    = "acme.okta.example"
  }
  type        = "okta"
  vault_entry = "okta-reader"
}

resource "vulnesis_access_connection" "github" {
  name = "github"
  github = {
    organization = "acme"
  }
  type         = "github"
  unidentified = "allow"
}

resource "vulnesis_access_connection" "aws" {
  name = "aws"
  aws = {
    account_id = "123456789012"
  }
  type = "aws"
}

resource "vulnesis_access_connection" "slack" {
  name = "slack"
  slack = {
    enterprise_id = "E0123ABCD"
  }
  type        = "slack"
  vault_entry = "slack-reader"
}
```

### Reference

Every argument that has a schema default, set to that default, plus the required arguments. Planned against a tenant it only sets values the tenant left unset. Every kind's reference file is also in [Vulnetix/platform-iac-examples](https://github.com/Vulnetix/platform-iac-examples), with the same document as YAML.

```terraform
# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessConnection/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_connection" "github" {
  name        = "github"
  direct      = "show"
  distinct    = "block"
  every_hours = 24
  github = {
    organization = "acme"
  }
  type         = "github"
  unidentified = "block"
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) The object's name (`metadata.name`), unique per kind within the tenant. Changing it replaces the object.
- `type` (String) The provider. The settings are in the field of the same name. One of `entra`, `google`, `okta`, `github`, `aws`, `slack`.

### Optional

- `annotations` (Map of String) Free key/value notes for people and tools (`metadata.annotations`), such as a ticket link.
- `aws` (Attributes) AWS IAM, through the role of the AWS integration. It needs no secret. (see [below for nested schema](#nestedatt--aws))
- `direct` (String) For what is blocked here. show: it is listed with the steps to end it. button: an owner can end it from the console, which needs write permission at the provider. automatic: each read ends it, exact matches only, and never more than 10 at once: then it stops and asks. An owner has to look at a trial run in the console before automatic starts. One of `show`, `button`, `automatic`. Schema default: `show`.
- `display_name` (String) What the console shows. Left out, the metadata.name.
- `distinct` (String) What to do with one that works on its own at the provider. allow: it is only listed. block: it is marked as going around the broker, and direct says what happens then. One of `block`, `allow`. Schema default: `block`.
- `entra` (Attributes) Microsoft Entra ID. The secret is the client secret of an app registration of yours. (see [below for nested schema](#nestedatt--entra))
- `every_hours` (Number) How often to read. Schema default: `24`.
- `github` (Attributes) GitHub, through the Vulnesis GitHub App that is already installed. It needs no secret. Classic personal access tokens cannot be listed by anybody. (see [below for nested schema](#nestedatt--github))
- `google` (Attributes) Google Workspace. The secret is the key file of a service account with domain-wide delegation. (see [below for nested schema](#nestedatt--google))
- `labels` (Map of String) Free key/value labels (`metadata.labels`). Stored with the object, never interpreted by the server.
- `okta` (Attributes) Okta. The secret is the private key of a service app, as a JWK. (see [below for nested schema](#nestedatt--okta))
- `slack` (Attributes) Slack, on the Enterprise plan only. The secret is a token of an org admin with admin.apps:read. (see [below for nested schema](#nestedatt--slack))
- `unidentified` (String) What to do with a token without a known holder at the provider. allow: it is only listed. block: it is marked as going around the broker, and direct says what happens then. One of `block`, `allow`. Schema default: `block`.
- `vault_entry` (String) The metadata.name of the VaultEntry that holds the secret for reading. Not for github and aws.

### Read-Only

- `id` (String) The object's name, the same as `name`.
- `status` (Attributes) What the server says about the object beyond its spec. (see [below for nested schema](#nestedatt--status))

<a id="nestedatt--aws"></a>
### Nested Schema for `aws`

Required:

- `account_id` (String) The account id.


<a id="nestedatt--entra"></a>
### Nested Schema for `entra`

Required:

- `client_id` (String) The application (client) id.
- `tenant_id` (String) The directory (tenant) id.


<a id="nestedatt--github"></a>
### Nested Schema for `github`

Required:

- `organization` (String) The organisation at GitHub.


<a id="nestedatt--google"></a>
### Nested Schema for `google`

Required:

- `admin` (String) The email address of the administrator it reads as.
- `domain` (String) The primary domain.


<a id="nestedatt--okta"></a>
### Nested Schema for `okta`

Required:

- `client_id` (String) The client id of the service app.
- `domain` (String) The Okta domain, such as acme.okta.com.


<a id="nestedatt--slack"></a>
### Nested Schema for `slack`

Required:

- `enterprise_id` (String) The id of the Enterprise organisation.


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
# Import an existing AccessConnection by its name (metadata.name).
terraform import vulnesis_access_connection.github github
```
