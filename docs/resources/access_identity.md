---
page_title: "vulnesis_access_identity Resource - vulnesis"
subcategory: ""
description: |-
  Ties a member or service account to the accounts and keys it signs in with, so the Access Broker knows a tunnel key or an account at your own provider as that person. It makes no new person: Member and ServiceAccount do that, and the role comes from them. Deleting the document removes the links; the member stays.
  An object of this kind can reference Member, ServiceAccount objects. Reference those resources' attributes, or add depends_on, so Terraform applies them first.
  Manages the AccessIdentity config kind through /config/objects/AccessIdentity/{name}. Applies are recorded with the provider's manager, so a GitOps vulnetix config apply --prune leaves this object alone.
  Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as ApiSpecSource, RiskStrategy and VexSource) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as Organization). Some kinds wait on a person after they are applied (an invited Member, a Slack connection): status.phase says so, and Terraform does not wait.
---

# vulnesis_access_identity (Resource)

Ties a member or service account to the accounts and keys it signs in with, so the Access Broker knows a tunnel key or an account at your own provider as that person. It makes no new person: Member and ServiceAccount do that, and the role comes from them. Deleting the document removes the links; the member stays.

An object of this kind can reference `Member`, `ServiceAccount` objects. Reference those resources' attributes, or add `depends_on`, so Terraform applies them first.

Manages the `AccessIdentity` config kind through `/config/objects/AccessIdentity/{name}`. Applies are recorded with the provider's `manager`, so a GitOps `vulnetix config apply --prune` leaves this object alone.

Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as `ApiSpecSource`, `RiskStrategy` and `VexSource`) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as `Organization`). Some kinds wait on a person after they are applied (an invited `Member`, a Slack connection): `status.phase` says so, and Terraform does not wait.

## Example Usage

### Minimal

The arguments the kind requires, and nothing else.

```terraform
# Only the arguments the kind requires. From config-schemas examples/AccessIdentity/minimal.yaml.

resource "vulnesis_access_identity" "sam" {
  name   = "sam"
  member = "sam@acme.example"
}
```

### Advanced

Every argument the kind supports. A secret is a write-only `*_wo` argument fed from an ephemeral variable, so it never reaches the plan or the state; change `*_wo_version` to send a new value.

```terraform
# Every argument the kind supports. From config-schemas examples/AccessIdentity/advanced.yaml.

resource "vulnesis_access_identity" "sam" {
  name   = "sam"
  groups = ["operators"]
  links = [
    {
      public_key = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
      type       = "wireguard"
    },
    {
      issuer  = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
      subject = "q1w2e3r4t5"
      type    = "oidc"
    },
    {
      email  = "sam@acme.example"
      issuer = "https://idp.example-tailnet.ts.net"
      type   = "oidc"
    },
  ]
  member = "sam@acme.example"
}

resource "vulnesis_access_identity" "build" {
  name = "build"
  links = [
    {
      subject = "build"
      type    = "custom"
    },
  ]
  service_account = "build"
}

resource "vulnesis_access_identity" "kim" {
  name = "kim"
  links = [
    {
      issuer  = "http://www.okta.com/exk1example"
      subject = "kim@acme.example"
      type    = "saml"
    },
    {
      public_key = "ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA kim@laptop"
      type       = "ssh"
    },
    {
      public_key = "npub180cvv07tjdrrgpa0j7j7tmnyl2yr6yr7l8j4s3evf6u64th6gkwsyjh6w6"
      type       = "nostr"
    },
    {
      public_key = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"
      type       = "sqrl"
    },
    {
      subject = "did:plc:abcdefghijklmnopqrstuvwx"
      type    = "bluesky"
    },
    {
      subject = "did:web:kim.example"
      type    = "did"
    },
  ]
  member = "kim@acme.example"
}

resource "vulnesis_access_identity" "release_notes_agent" {
  name = "release-notes-agent"
  links = [
    {
      issuer  = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
      subject = "77777777-aaaa-bbbb-cccc-dddddddddddd"
      type    = "oidc"
    },
    {
      issuer  = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
      subject = "66666666-aaaa-bbbb-cccc-dddddddddddd"
      type    = "actor"
    },
    {
      issuer  = "https://login.microsoftonline.com/11111111-2222-3333-4444-555555555555/v2.0"
      subject = "66666666-aaaa-bbbb-cccc-dddddddddddd"
      type    = "client"
    },
    {
      issuer = "https://agents.acme.example"
      type   = "webBotAuth"
    },
  ]
  non_human = {
    expires_at   = "2027-06-30T00:00:00Z"
    kind         = "agent"
    owners       = ["sam@acme.example"]
    purpose      = "Writes the release notes from merged pull requests"
    review_every = 90
  }
}
```

### Reference

Every argument that has a schema default, set to that default, plus the required arguments. Planned against a tenant it only sets values the tenant left unset. Every kind's reference file is also in [Vulnetix/platform-iac-examples](https://github.com/Vulnetix/platform-iac-examples), with the same document as YAML.

```terraform
# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessIdentity/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_identity" "sam" {
  name   = "sam"
  member = "sam@acme.example"
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) The object's name (`metadata.name`), unique per kind within the tenant. Changing it replaces the object.

### Optional

- `annotations` (Map of String) Free key/value notes for people and tools (`metadata.annotations`), such as a ticket link.
- `groups` (Set of String) Groups for AccessRules to name, beside those the sign-in itself tells. A user group that Vulnesis derived from somebody's programs is only a suggestion until it is written here.
- `labels` (Map of String) Free key/value labels (`metadata.labels`). Stored with the object, never interpreted by the server.
- `links` (Attributes Set) What the identity signs in with. A key or account belongs to one identity only. (see [below for nested schema](#nestedatt--links))
- `member` (String) The member's email address, in lower case. The links of somebody who is only invited work once they accept.
- `non_human` (Attributes) An agent or service that signs in with an account of its own elsewhere, such as an app registration at Entra. It has no role in the organisation and no Vulnesis API key. For one of your own that needs a key, use serviceAccount. (see [below for nested schema](#nestedatt--non_human))
- `service_account` (String) The metadata.name of a ServiceAccount, for a machine.

### Read-Only

- `id` (String) The object's name, the same as `name`.
- `status` (Attributes) What the server says about the object beyond its spec. (see [below for nested schema](#nestedatt--status))

<a id="nestedatt--links"></a>
### Nested Schema for `links`

Required:

- `type` (String) wireguard: a tunnel key. oidc: an account at an OpenID Connect provider, tsidp included. saml: an account at a SAML provider. ssh, nostr, sqrl: a public key. bluesky, did: a DID. custom: the subject of a header or hmac method. actor: an agent as tokens of people name it in their outermost act claim. client: an app as tokens name it in azp, appid or client_id; it is only ever shown, and proves nothing. webBotAuth: a key directory. One of `wireguard`, `oidc`, `saml`, `ssh`, `nostr`, `sqrl`, `bluesky`, `did`, `custom`, `actor`, `client`, `webBotAuth`.

Optional:

- `email` (String) For oidc, instead of subject: the account's email address. It counts only when the token says the provider has verified it. Prefer subject where you know it, because an address can be given to somebody else.
- `issuer` (String) The provider's issuer address or entity id, exactly as its tokens or answers write it. For actor and client, the issuer of the token, or of the act claim when that names one. For webBotAuth, the https address of the key directory.
- `public_key` (String) For wireguard, the peer's public key in base64. For ssh, the line of the .pub file. For nostr, the npub. For sqrl, the identity key that the broker shows after a first sign-in.
- `subject` (String) For oidc, the account's sub claim, which never changes. For saml, the NameID or the attribute the method names. For bluesky and did, the DID. For custom, the subject the method names. For actor, the sub of the act claim, or for Entra the id of the app. For client, the id of the app.


<a id="nestedatt--non_human"></a>
### Nested Schema for `non_human`

Required:

- `kind` (String) agent: it decides by itself what to do, such as an AI agent. service: it does what it was programmed to do. One of `agent`, `service`.
- `owners` (Set of String) The members who answer for it, by email address. What a provider names as its sponsor or owner is shown, and is not this.

Optional:

- `expires_at` (String) From then on it gets in nowhere.
- `purpose` (String) What it is for.
- `review_every` (Number) After how many days somebody has to look at it again. It goes on working, and is shown under Needs attention. Schema default: `180`.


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
# Import an existing AccessIdentity by its name (metadata.name).
terraform import vulnesis_access_identity.sam sam
```
