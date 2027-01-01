---
page_title: "vulnesis_access_rule Resource - vulnesis"
subcategory: ""
description: |-
  Who may do what through the Access Broker: open apps, or run programs on enrolled hosts. Every rule is tested on every request and every start of a program, and the order does not matter: one matching deny refuses, and without a matching allow it is refused. Different fields must all hold; inside one field one value is enough. What could not be checked counts against the caller.
  An object of this kind can reference AccessApp, AccessAuthMethod, AccessHost, AccessHostMethod, AccessIdentity, AccessList, AccessProgram, VaultEntry objects. Reference those resources' attributes, or add depends_on, so Terraform applies them first.
  Manages the AccessRule config kind through /config/objects/AccessRule/{name}. Applies are recorded with the provider's manager, so a GitOps vulnetix config apply --prune leaves this object alone.
  Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as ApiSpecSource, RiskStrategy and VexSource) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as Organization). Some kinds wait on a person after they are applied (an invited Member, a Slack connection): status.phase says so, and Terraform does not wait.
---

# vulnesis_access_rule (Resource)

Who may do what through the Access Broker: open apps, or run programs on enrolled hosts. Every rule is tested on every request and every start of a program, and the order does not matter: one matching deny refuses, and without a matching allow it is refused. Different fields must all hold; inside one field one value is enough. What could not be checked counts against the caller.

An object of this kind can reference `AccessApp`, `AccessAuthMethod`, `AccessHost`, `AccessHostMethod`, `AccessIdentity`, `AccessList`, `AccessProgram`, `VaultEntry` objects. Reference those resources' attributes, or add `depends_on`, so Terraform applies them first.

Manages the `AccessRule` config kind through `/config/objects/AccessRule/{name}`. Applies are recorded with the provider's `manager`, so a GitOps `vulnetix config apply --prune` leaves this object alone.

Most kinds merge: an argument removed from the configuration is no longer managed, and keeps its last value on the server. A kind that is wholly declared (most of them, such as `ApiSpecSource`, `RiskStrategy` and `VexSource`) is replaced instead: a removed argument goes back to its default. Destroying the resource deletes the object, or lets go of it for a kind the server never deletes (such as `Organization`). Some kinds wait on a person after they are applied (an invited `Member`, a Slack connection): `status.phase` says so, and Terraform does not wait.

## Example Usage

### Minimal

The arguments the kind requires, and nothing else.

```terraform
# Only the arguments the kind requires. From config-schemas examples/AccessRule/minimal.yaml.

resource "vulnesis_access_rule" "everybody" {
  name   = "everybody"
  effect = "allow"
}
```

### Advanced

Every argument the kind supports. A secret is a write-only `*_wo` argument fed from an ephemeral variable, so it never reaches the plan or the state; change `*_wo_version` to send a new value.

```terraform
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
```

### Reference

Every argument that has a schema default, set to that default, plus the required arguments. Planned against a tenant it only sets values the tenant left unset. Every kind's reference file is also in [Vulnetix/platform-iac-examples](https://github.com/Vulnetix/platform-iac-examples), with the same document as YAML.

```terraform
# Every argument with a schema default, set to that default, plus the required
# arguments from config-schemas examples/AccessRule/minimal.yaml. A plan only sets values
# a tenant left unset. See advanced.tf for the arguments that have no default.

resource "vulnesis_access_rule" "everybody" {
  name   = "everybody"
  effect = "allow"
  who = {
    anonymous = false
  }
}
```

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `effect` (String) One of `allow`, `deny`.
- `name` (String) The object's name (`metadata.name`), unique per kind within the tenant. Changing it replaces the object.

### Optional

- `annotations` (Map of String) Free key/value notes for people and tools (`metadata.annotations`), such as a ticket link.
- `apps` (Set of String) The apps it is about, each the metadata.name of an AccessApp. Left out: every app, unless programs is there.
- `claims` (Attributes Set) What the sign-in must say about the caller. Every entry must hold. (see [below for nested schema](#nestedatt--claims))
- `expires_at` (String) When the rule stops to count.
- `labels` (Map of String) Free key/value labels (`metadata.labels`). Stored with the object, never interpreted by the server.
- `programs` (Set of String) The programs it is about, each the metadata.name of an AccessProgram, or * for every program. A rule is about apps or about programs, never both, and one without this field never permits a program.
- `reason` (String) Why the rule is there, for the people who review it.
- `request` (Attributes) What is asked for. (see [below for nested schema](#nestedatt--request))
- `ringfence` (Attributes) What a running program may touch. An area that is left out is not limited. Everything the program starts is held to the same. (see [below for nested schema](#nestedatt--ringfence))
- `secrets` (Set of String) The keys that it is about, each the shield.name of a VaultEntry. Then request is the request to the service, and not one to the broker. A rule is about apps, programs or keys, and only one with this field permits the use of a key.
- `source` (Attributes) Where the request comes from. (see [below for nested schema](#nestedatt--source))
- `when` (String) A CEL condition over the access variables (host, method, path, headers, query, body, ip, country, asn, identity, email, groups, role, signedInWith, claims, now). A condition that cannot be evaluated counts as true for a deny and as false for an allow. The body is always empty here: who may pass is decided before it is read. A CEL expression, evaluated in the `access` environment.
- `who` (Attributes) Whom it is about. Left out, an allow is for every signed-in caller and a deny is for everybody. (see [below for nested schema](#nestedatt--who))

### Read-Only

- `id` (String) The object's name, the same as `name`.
- `status` (Attributes) What the server says about the object beyond its spec. (see [below for nested schema](#nestedatt--status))

<a id="nestedatt--claims"></a>
### Nested Schema for `claims`

Required:

- `claim` (String) The claim's name, or a JSON pointer into it, such as /realm_access/roles.

Optional:

- `any_of` (String) The claim, or an item of it when it is a list, is one of these. A JSON-encoded value; use jsonencode().
- `like` (Set of String) The same, for texts in which * is any run of characters.
- `present` (Boolean) Whether the claim is there at all.
- `words` (Set of String) One of these is a word of the claim, as in an OAuth scope.


<a id="nestedatt--request"></a>
### Nested Schema for `request`

Optional:

- `hosts` (Set of String) Names the client used, without a port. *.acme.example is every name below acme.example.
- `methods` (Set of String) HTTP methods, in upper case.
- `paths` (Set of String) Paths. In a path * is anything up to the next slash and ** in the place of a folder is any number of folders.


<a id="nestedatt--ringfence"></a>
### Nested Schema for `ringfence`

Optional:

- `devices` (Attributes) Which kinds of devices it may open. (see [below for nested schema](#nestedatt--ringfence--devices))
- `memory` (Attributes) What it may do with memory. (see [below for nested schema](#nestedatt--ringfence--memory))
- `network` (Attributes) Which addresses it may connect to. (see [below for nested schema](#nestedatt--ringfence--network))
- `programs` (Attributes) Which programs it may start. They are held to this ringfence too. (see [below for nested schema](#nestedatt--ringfence--programs))
- `read_files` (Attributes) Which files it may read. Its own program files and libraries are always readable. (see [below for nested schema](#nestedatt--ringfence--read_files))
- `sockets` (Attributes) Which Unix sockets and D-Bus services it may talk to. (see [below for nested schema](#nestedatt--ringfence--sockets))
- `watch_only` (Boolean) true only writes down what would be refused. Schema default: `false`.
- `write_files` (Attributes) Which files it may write, make, rename or delete. (see [below for nested schema](#nestedatt--ringfence--write_files))

<a id="nestedatt--ringfence--devices"></a>
### Nested Schema for `ringfence.devices`

Required:

- `otherwise` (String) For what neither list names. One of `allow`, `deny`.

Optional:

- `allow` (Set of String) camera, microphone, input, usb, storage, gpu, serial, or *.
- `deny` (Set of String) The same. It wins over allow.


<a id="nestedatt--ringfence--memory"></a>
### Nested Schema for `ringfence.memory`

Required:

- `otherwise` (String) For what neither list names. One of `allow`, `deny`.

Optional:

- `allow` (Set of String) executable: make memory executable that it wrote. trace: read or change the memory of other programs. anonymous: run a program that is in no file.
- `deny` (Set of String) The same. It wins over allow.


<a id="nestedatt--ringfence--network"></a>
### Nested Schema for `ringfence.network`

Required:

- `otherwise` (String) For what neither list names. One of `allow`, `deny`.

Optional:

- `allow` (Set of String) Names, *.names, networks in CIDR form, * for any, or private for local networks; each with a port after a colon if you like. An IPv6 address with a port is written in brackets.
- `deny` (Set of String) The same. It wins over allow.


<a id="nestedatt--ringfence--programs"></a>
### Nested Schema for `ringfence.programs`

Required:

- `otherwise` (String) For what neither list names. One of `allow`, `deny`.

Optional:

- `allow` (Set of String) Each the metadata.name of an AccessProgram, a full path, or *.
- `deny` (Set of String) The same. It wins over allow.


<a id="nestedatt--ringfence--read_files"></a>
### Nested Schema for `ringfence.read_files`

Required:

- `otherwise` (String) For what neither list names. One of `allow`, `deny`.

Optional:

- `allow` (Set of String) Full paths, or paths from the person's home directory with ~/. * is part of one name and ** any number of folders.
- `deny` (Set of String) The same. It wins over allow.


<a id="nestedatt--ringfence--sockets"></a>
### Nested Schema for `ringfence.sockets`

Required:

- `otherwise` (String) For what neither list names. One of `allow`, `deny`.

Optional:

- `allow` (Set of String) The path of a socket, @ and the name of an abstract one, or dbus: and a bus name.
- `deny` (Set of String) The same. It wins over allow.


<a id="nestedatt--ringfence--write_files"></a>
### Nested Schema for `ringfence.write_files`

Required:

- `otherwise` (String) For what neither list names. One of `allow`, `deny`.

Optional:

- `allow` (Set of String) Full paths, or paths from the person's home directory with ~/. * is part of one name and ** any number of folders.
- `deny` (Set of String) The same. It wins over allow.



<a id="nestedatt--source"></a>
### Nested Schema for `source`

Optional:

- `asns` (Set of Number) Numbers of the networks on the internet (AS numbers). A self-hosted broker does not know them.
- `cidrs` (Set of String) Networks in CIDR form, or single addresses.
- `countries` (Set of String) ISO 3166-1 country codes. A self-hosted broker does not know the country.
- `lists` (Set of String) Each the metadata.name of an AccessList that must hold the address.
- `user_agents` (Set of String) User agents. * is any run of characters. A client can write what it likes here.


<a id="nestedatt--who"></a>
### Nested Schema for `who`

Optional:

- `anonymous` (Boolean) true makes an allow count for callers without an identity too, in an app that accepts the method none. Schema default: `false`.
- `emails` (Set of String) Verified email addresses. * is any run of characters, so *@acme.example is everybody there.
- `groups` (Set of String) Groups, from the sign-in or the AccessIdentity.
- `host_groups` (Set of String) Groups of enrolled hosts, from the AccessHost or the AccessHostProfile.
- `host_methods` (Set of String) How the host proved which one it is, each the metadata.name of an AccessHostMethod.
- `hosts` (Set of String) Enrolled hosts, each the metadata.name of an AccessHost. An allow for programs that names hosts counts for everybody there and for services, unless it also names people.
- `identities` (Set of String) Each the metadata.name of an AccessIdentity.
- `kinds` (Set of String) What kind of caller. person: no sign of anything else. agent, service: one on its own, and in a deny also one that acts for a person. unidentified: one that says what it is without proof; it needs no sign-in. Left out of an allow: people, and agents that act for them. Left out of a deny: everybody. What acts for a person never gets more than the person, so an allow for agents alone gives it nothing.
- `methods` (Set of String) How they signed in, each the metadata.name of an AccessAuthMethod.
- `roles` (Set of String) Roles in the organisation.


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
# Import an existing AccessRule by its name (metadata.name).
terraform import vulnesis_access_rule.everybody everybody
```
