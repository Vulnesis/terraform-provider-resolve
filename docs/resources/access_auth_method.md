---
page_title: "vulnesis_access_auth_method Resource - vulnesis"
subcategory: ""
description: |-
  One way for callers of the Access Broker to prove who they are. A proof is worth nothing by itself: it has to be linked to a member or service account by an AccessIdentity, except for cidr, which names a network, and none.
  An object of this kind can reference VaultEntry objects. Reference those resources' attributes, or add depends_on, so Terraform applies them first.
  Manages the AccessAuthMethod config kind through /config/objects/AccessAuthMethod/{name}. Applies are recorded with the provider's manager, so a GitOps vulnetix config apply --prune leaves this object alone.
  Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as ApiSpecSource, RiskStrategy and VexSource) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as Organization). Some kinds wait on a person after they are applied (an invited Member, a Slack connection): status.phase says so, and Terraform does not wait.
---

# vulnesis_access_auth_method (Resource)

One way for callers of the Access Broker to prove who they are. A proof is worth nothing by itself: it has to be linked to a member or service account by an AccessIdentity, except for cidr, which names a network, and none.

An object of this kind can reference `VaultEntry` objects. Reference those resources' attributes, or add `depends_on`, so Terraform applies them first.

Manages the `AccessAuthMethod` config kind through `/config/objects/AccessAuthMethod/{name}`. Applies are recorded with the provider's `manager`, so a GitOps `vulnetix config apply --prune` leaves this object alone.

Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as `ApiSpecSource`, `RiskStrategy` and `VexSource`) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as `Organization`). Some kinds wait on a person after they are applied (an invited `Member`, a Slack connection): `status.phase` says so, and Terraform does not wait.

## Example Usage

### Minimal

The arguments the kind requires, and nothing else.

```terraform
# Only the arguments the kind requires. From config-schemas examples/AccessAuthMethod/minimal.yaml.

resource "vulnesis_access_auth_method" "vulnesis" {
  name = "vulnesis"
  type = "vulnesis"
}
```

### Advanced

Every argument the kind supports. A secret is a write-only `*_wo` argument fed from an ephemeral variable, so it never reaches the plan or the state; change `*_wo_version` to send a new value.

```terraform
# Every argument the kind supports. From config-schemas examples/AccessAuthMethod/advanced.yaml.

resource "vulnesis_access_auth_method" "entra" {
  name         = "entra"
  display_name = "Acme account"
  oidc = {
    audiences     = ["api://access-broker"]
    client_id     = "99999999-8888-7777-6666-555555555555"
    client_secret = "entra-broker"
    groups_claim  = "groups"
    issuer        = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
    require_claims = {
      tid = "11111111-2222-3333-4444-555555555555"
    }
    scopes = ["email", "profile"]
  }
  type = "oidc"
}

resource "vulnesis_access_auth_method" "tailnet" {
  name = "tailnet"
  tailscale = {
    client_id     = "access-broker"
    client_secret = "tsidp-broker"
    issuer        = "https://idp.example-tailnet.ts.net"
    tailnet       = "acme.example"
  }
  type = "tailscale"
}

resource "vulnesis_access_auth_method" "office" {
  name = "office"
  cidr = {
    name   = "office"
    ranges = ["203.0.113.0/24", "2001:db8:12::/48"]
  }
  type = "cidr"
}

resource "vulnesis_access_auth_method" "build_jobs" {
  name = "build-jobs"
  header = {
    header  = "X-Build-Key"
    key     = "build-key"
    subject = "build"
  }
  type = "header"
}

resource "vulnesis_access_auth_method" "partner" {
  name = "partner"
  hmac = {
    key     = "partner-key"
    subject = "partner"
  }
  type = "hmac"
}

resource "vulnesis_access_auth_method" "okta" {
  name         = "okta"
  display_name = "Acme Okta"
  saml = {
    certificates      = ["MIICAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"]
    groups_attribute  = "groups"
    issuer            = "http://www.okta.com/exk1example"
    sign_in_url       = "https://acme.okta.example/app/access/exk1example/sso/saml"
    subject_attribute = "employeeId"
  }
  type = "saml"
}

resource "vulnesis_access_auth_method" "ssh" {
  name = "ssh"
  type = "ssh"
}

resource "vulnesis_access_auth_method" "nostr" {
  name = "nostr"
  type = "nostr"
}

resource "vulnesis_access_auth_method" "did" {
  name = "did"
  type = "did"
}

resource "vulnesis_access_auth_method" "sqrl" {
  name = "sqrl"
  type = "sqrl"
}

resource "vulnesis_access_auth_method" "bluesky" {
  name = "bluesky"
  bluesky = {
    server = "https://pds.acme.example"
  }
  type = "bluesky"
}

resource "vulnesis_access_auth_method" "signed_agents" {
  name = "signed-agents"
  type = "webBotAuth"
  web_bot_auth = {
    directories = ["https://agents.acme.example", "https://keys.example.com/agents/release-notes"]
  }
}
```

### Reference

Every argument that has a schema default, set to that default, plus the required arguments. Planned against a tenant it only sets values the tenant left unset. Every kind's reference file is also in [Vulnetix/platform-iac-examples](https://github.com/Vulnetix/platform-iac-examples), with the same document as YAML.

```terraform
# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessAuthMethod/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_auth_method" "vulnesis" {
  name = "vulnesis"
  type = "vulnesis"
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) The object's name (`metadata.name`), unique per kind within the tenant. Changing it replaces the object.
- `type` (String) vulnesis: the person's Vulnesis account; every member is linked already. oidc: your own OpenID Connect provider, in a browser or with a token a machine sends. tailscale: a tailnet's own provider, tsidp. wireguard: the key of the tunnel the request came through; self-hosted only, because the broker must be the end of the tunnel. cidr: a network, whose callers share one identity. header: a key in a header. hmac: a signature over the request. saml: your own SAML 2.0 provider, in a browser. ssh: an SSH key, by a signature that ssh-keygen makes, in a browser or for each request. nostr: a Nostr key, by a browser extension or a NIP-98 event for each request. bluesky: a Bluesky or other AT Protocol account. did: a did:key, did:web or did:plc, by a token its key signs. sqrl: a SQRL client. webBotAuth: a bot or agent that signs its requests with a key of its directory (Web Bot Auth). none: no proof; callers are logged by address and user agent, and only rules with who.anonymous let them in. One of `vulnesis`, `oidc`, `tailscale`, `wireguard`, `cidr`, `header`, `hmac`, `saml`, `ssh`, `nostr`, `bluesky`, `did`, `sqrl`, `webBotAuth`, `none`.

### Optional

- `annotations` (Map of String) Free key/value notes for people and tools (`metadata.annotations`), such as a ticket link.
- `bluesky` (Attributes) Settings for type bluesky. Left out: accounts at bsky.social. (see [below for nested schema](#nestedatt--bluesky))
- `cidr` (Attributes) Settings for type cidr. (see [below for nested schema](#nestedatt--cidr))
- `display_name` (String) The name on the sign-in page. Left out, the type's own name is shown.
- `header` (Attributes) Settings for type header. (see [below for nested schema](#nestedatt--header))
- `hmac` (Attributes) Settings for type hmac. The caller sends X-Access-Time (seconds since 1970), X-Access-Nonce and X-Access-Signature, an HMAC-SHA256 over the lines method, host, path with query, time, nonce and the SHA-256 of the body in hex. A signature works once, for 5 minutes. (see [below for nested schema](#nestedatt--hmac))
- `labels` (Map of String) Free key/value labels (`metadata.labels`). Stored with the object, never interpreted by the server.
- `oidc` (Attributes) Settings for type oidc. (see [below for nested schema](#nestedatt--oidc))
- `saml` (Attributes) Settings for type saml. Give the provider https://access.vulnes.is/.access/saml as the entity id (audience) and https://access.vulnes.is/.access/callback as the reply address (ACS), or the same paths at a self-hosted broker's own address. The provider must sign the assertion with SHA-256 or better and must not encrypt it. Only sign-ins that begin at the broker are accepted. (see [below for nested schema](#nestedatt--saml))
- `tailscale` (Attributes) Settings for type tailscale. Run tsidp in the tailnet with Funnel on. Clients need nothing new, and somebody outside the tailnet cannot sign in. (see [below for nested schema](#nestedatt--tailscale))
- `web_bot_auth` (Attributes) Settings for type webBotAuth. (see [below for nested schema](#nestedatt--web_bot_auth))

### Read-Only

- `id` (String) The object's name, the same as `name`.
- `status` (Attributes) What the server says about the object beyond its spec. (see [below for nested schema](#nestedatt--status))

<a id="nestedatt--bluesky"></a>
### Nested Schema for `bluesky`

Required:

- `server` (String) The sign-in server of the accounts, when it is not https://bsky.social. An account signs in only at the server that its own data server names.


<a id="nestedatt--cidr"></a>
### Nested Schema for `cidr`

Required:

- `ranges` (Set of String) Networks in CIDR form, or single addresses.

Optional:

- `name` (String) What the network is called in rules and logs, as the identity network:<name>. Left out: metadata.name.


<a id="nestedatt--header"></a>
### Nested Schema for `header`

Required:

- `header` (String) The header that holds the key. It is removed before the request goes on.
- `key` (String) The metadata.name of the VaultEntry with the key.
- `subject` (String) The name this proof goes by. An AccessIdentity links it to a service account or member with a link of type custom.


<a id="nestedatt--hmac"></a>
### Nested Schema for `hmac`

Required:

- `key` (String) The metadata.name of the VaultEntry with the shared key.
- `subject` (String) The name this proof goes by. An AccessIdentity links it to a service account or member with a link of type custom.


<a id="nestedatt--oidc"></a>
### Nested Schema for `oidc`

Required:

- `client_id` (String) The client id the provider gave the broker. Register https://access.vulnes.is/.access/callback/<organisation id>/<name of this method> as the redirect address. The console shows it. A self-hosted broker has the same path at its own address.
- `issuer` (String) The provider's issuer address, exactly as its tokens write it. Its settings are read from /.well-known/openid-configuration under it.

Optional:

- `audiences` (Set of String) The audiences accepted on a token that a machine sends as Authorization: Bearer. Left out: the client id.
- `client_secret` (String) The metadata.name of the VaultEntry with the client secret. Left out, the broker is a public client. PKCE is used either way.
- `groups_claim` (String) The claim that holds the caller's groups. Left out: groups.
- `require_claims` (Map of String) Claims every token must have, with the exact value, such as the tenant id of a provider that many organisations share.
- `scopes` (Set of String) Scopes to ask for beside openid. Left out: email and profile.


<a id="nestedatt--saml"></a>
### Nested Schema for `saml`

Required:

- `certificates` (Set of String) The provider's signing certificates, in base64 without the BEGIN and END lines. Two while it changes them.
- `issuer` (String) The provider's entity id, exactly as its answers write it.
- `sign_in_url` (String) Where the provider takes sign-in requests by redirect.

Optional:

- `groups_attribute` (String) The attribute that holds the caller's groups. Left out: none are read.
- `subject_attribute` (String) The attribute that says who it is. Left out: the NameID, which must not be a transient one.


<a id="nestedatt--tailscale"></a>
### Nested Schema for `tailscale`

Required:

- `client_id` (String) The client id registered in tsidp.
- `issuer` (String) The provider's issuer address, exactly as its tokens write it. Its settings are read from /.well-known/openid-configuration under it.
- `tailnet` (String) The tailnet's name, such as acme.example. A token from any other is refused.

Optional:

- `client_secret` (String) The metadata.name of the VaultEntry with the client secret.


<a id="nestedatt--web_bot_auth"></a>
### Nested Schema for `web_bot_auth`

Required:

- `directories` (Set of String) The key directories that are accepted, each by its https address, as the Signature-Agent header says it. Only a host: its well-known address. A host can have the directories of many agents, and only the one that is written here counts. A key proves that it is from there, and nothing about who runs it.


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
# Import an existing AccessAuthMethod by its name (metadata.name).
terraform import vulnesis_access_auth_method.vulnesis vulnesis
```
