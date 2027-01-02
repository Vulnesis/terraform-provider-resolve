---
page_title: "vulnesis_permission_set Resource - vulnesis"
subcategory: ""
description: |-
  A named group of people and service accounts with package firewall settings of its own. Every setting it does not have comes from the organisation's PackageFirewallPolicy. Its allow and deny entries are PackageList objects that name it in spec.permissionSet; they count together with the organisation's, and a deny entry of either always wins. A login is in one set at most. To change a set made in the console, use its UUID as metadata.name. Deleting a set deletes its settings and lists, and its members get the organisation's again. Hosted package firewall only.
  An object of this kind can reference MessagingConnection, Member, PackageFirewallPolicy, ServiceAccount objects. Reference those resources' attributes, or add depends_on, so Terraform applies them first.
  Manages the PermissionSet config kind through /config/objects/PermissionSet/{name}. Applies are recorded with the provider's manager, so a GitOps vulnetix config apply --prune leaves this object alone.
  Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as ApiSpecSource, RiskStrategy and VexSource) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as Organization). Some kinds wait on a person after they are applied (an invited Member, a Slack connection): status.phase says so, and Terraform does not wait.
---

# vulnesis_permission_set (Resource)

A named group of people and service accounts with package firewall settings of its own. Every setting it does not have comes from the organisation's PackageFirewallPolicy. Its allow and deny entries are PackageList objects that name it in spec.permissionSet; they count together with the organisation's, and a deny entry of either always wins. A login is in one set at most. To change a set made in the console, use its UUID as metadata.name. Deleting a set deletes its settings and lists, and its members get the organisation's again. Hosted package firewall only.

An object of this kind can reference `MessagingConnection`, `Member`, `PackageFirewallPolicy`, `ServiceAccount` objects. Reference those resources' attributes, or add `depends_on`, so Terraform applies them first.

Manages the `PermissionSet` config kind through `/config/objects/PermissionSet/{name}`. Applies are recorded with the provider's `manager`, so a GitOps `vulnetix config apply --prune` leaves this object alone.

Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as `ApiSpecSource`, `RiskStrategy` and `VexSource`) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as `Organization`). Some kinds wait on a person after they are applied (an invited `Member`, a Slack connection): `status.phase` says so, and Terraform does not wait.

## Example Usage

### Minimal

The arguments the kind requires, and nothing else.

```terraform
# Only the arguments the kind requires. From config-schemas examples/PermissionSet/minimal.yaml.

resource "vulnesis_permission_set" "build_bots" {
  name = "build-bots"
}
```

### Advanced

Every argument the kind supports. A secret is a write-only `*_wo` argument fed from an ephemeral variable, so it never reaches the plan or the state; change `*_wo_version` to send a new value.

```terraform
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
```

### Reference

Every argument that has a schema default, set to that default, plus the required arguments. Planned against a tenant it only sets values the tenant left unset. Every kind's reference file is also in [Vulnetix/platform-iac-examples](https://github.com/Vulnetix/platform-iac-examples), with the same document as YAML.

```terraform
# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/PermissionSet/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_permission_set" "build_bots" {
  name = "build-bots"
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `name` (String) The object's name (`metadata.name`), unique per kind within the tenant. Changing it replaces the object.

### Optional

- `annotations` (Map of String) Free key/value notes for people and tools (`metadata.annotations`), such as a ticket link.
- `description` (String) What the set is for.
- `display_name` (String) The name the console shows, unique in the organisation. Left out, a new set is shown under its metadata.name.
- `labels` (Map of String) Free key/value labels (`metadata.labels`). Stored with the object, never interpreted by the server.
- `members` (Set of String) Who is in the set: the email of a person, or the name of a service account. When set, this is the whole list: a member not named leaves the set and gets the organisation's settings. A login in another set is refused.
- `messaging` (String) The metadata.name of the MessagingConnection that gets every request of the set. An empty string means none.
- `package_firewall` (Attributes) The settings the set has of its own, with the meaning they have in PackageFirewallPolicy. When set, this is the whole list: a setting not named here is the organisation's. An empty object takes every setting from the organisation. (see [below for nested schema](#nestedatt--package_firewall))
- `support` (String) The email of the support person: a member who answers the requests to allow a package, and who may change the settings and lists of this set. Only this person can use the links in a request. An empty string means nobody.

### Read-Only

- `id` (String) The object's name, the same as `name`.
- `status` (Attributes) What the server says about the object beyond its spec. (see [below for nested schema](#nestedatt--status))

<a id="nestedatt--package_firewall"></a>
### Nested Schema for `package_firewall`

Optional:

- `block` (Attributes) Signals that block a version on their own. false turns one off for the set. (see [below for nested schema](#nestedatt--package_firewall--block))
- `cooldown_days` (Number) Block a version published fewer than this many days ago. 0 turns it off for the set.
- `ecosystems` (Attributes Map) The set's posture per ecosystem, keyed by ecosystem. It counts before the set's mode. (see [below for nested schema](#nestedatt--package_firewall--ecosystems))
- `mirrors` (Attributes Set) The upstream registries for the set. A set with a mirror for an ecosystem uses only its own there; for the others it uses the organisation's. (see [below for nested schema](#nestedatt--package_firewall--mirrors))
- `mode` (String) The posture for the set. It counts before one the organisation has for an ecosystem. One of `enforce`, `warn`, `allowlist_only`.
- `thresholds` (Attributes) Block a version with a vulnerability scoring at or above a threshold. 0 turns that threshold off for the set. (see [below for nested schema](#nestedatt--package_firewall--thresholds))
- `version_lag` (Number) Block a version more than this many releases behind its package's newest servable release. 0 turns it off for the set.

<a id="nestedatt--package_firewall--block"></a>
### Nested Schema for `package_firewall.block`

Optional:

- `active` (Boolean) A vulnerability exploited in the wild.
- `bad_actors` (Boolean) A maintainer or signing key attributed to a known threat actor.
- `eol` (Boolean) The version's product is past end of life.
- `kev` (Boolean) A vulnerability in a known-exploited catalogue.
- `malware` (Boolean) Known malware.
- `poc` (Boolean) A vulnerability with a public proof of concept.
- `weaponized` (Boolean) A vulnerability with a weaponised exploit.


<a id="nestedatt--package_firewall--ecosystems"></a>
### Nested Schema for `package_firewall.ecosystems`

Required:

- `mode` (String) One of `enforce`, `warn`, `allowlist_only`.


<a id="nestedatt--package_firewall--mirrors"></a>
### Nested Schema for `package_firewall.mirrors`

Required:

- `ecosystem` (String) A package ecosystem the firewall proxies, by its firewall id. One of `go`, `go-dev`, `npm`, `pypi`, `cargo`, `gem`, `hex`, `pub`, `maven`, `nuget`, `composer`, `conan`, `conda`, `cran`, `julia`, `oci`, `debian`, `rpm`, `alpine`, `helm`, `chef`, `terraform`, `aur`, `arch`, `homebrew`, `homebrew-bottle`.
- `url` (String) The registry's base URL.

Optional:

- `active` (Boolean) Schema default: `true`.
- `priority` (Number) Order within the ecosystem, lowest tried first. Schema default: `0`.


<a id="nestedatt--package_firewall--thresholds"></a>
### Nested Schema for `package_firewall.thresholds`

Optional:

- `cess` (Number) Coalition ESS score, 0 to 10.
- `cvss` (Number) CVSS base score, 0 to 10.
- `epss` (Number) EPSS probability, 0 to 1.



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
# Import an existing PermissionSet by its name (metadata.name).
terraform import vulnesis_permission_set.build_bots build-bots
```
