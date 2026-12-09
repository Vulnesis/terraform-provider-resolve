---
page_title: "vulnesis Provider"
description: |-
  Manage Vulnetix configuration as code. Every resource is one vulnetix.com/v1 config document, generated from the kind schemas in config-schemas https://github.com/Vulnesis/config-schemas, and applied through the same server-side engine as vulnetix config apply.
---

# vulnesis Provider

Manage Vulnetix configuration as code. Every resource is one `vulnetix.com/v1` config document, generated from the kind schemas in [config-schemas](https://github.com/Vulnesis/config-schemas), and applied through the same server-side engine as `vulnetix config apply`.

Each resource is one config kind. Its arguments are the kind's `spec`, in snake case (`blockMalware` is `block_malware`), beside `name`, `labels` and `annotations` from its `metadata`. Every resource page shows a **Minimal** example (only the required arguments), an **Advanced** example (every argument) and how to import an existing object.

## Install

Terraform 1.11 or later, or OpenTofu 1.11 or later: the provider uses write-only arguments for secrets.

```terraform
terraform {
  required_providers {
    vulnesis = {
      source = "vulnesis/resolve"
    }
  }
}

# Minimal. The ApiKey of an admin or owner service account is read from
# VULNESIS_API_KEY and VULNESIS_ORG_ID, so nothing secret is in the
# configuration. Pass both from your CI secret store.
provider "vulnesis" {}
```

Run `terraform init` (or `tofu init`). OpenTofu reads the same `vulnesis/resolve` source from its own registry; nothing else changes.

## Authentication

The provider uses the credentials the Vulnetix CLI and API already accept; there is no separate Terraform token. Configure exactly one of:

- **An ApiKey** (recommended): `api_key` with `org_id`, or `VULNESIS_API_KEY` with `VULNESIS_ORG_ID`. Sent as `Authorization: ApiKey <org_id>:<api_key>`. A key that already starts with `<org_id>:` is not prefixed twice.
- **A bearer token**: `token`, or `VULNESIS_API_TOKEN`. An Authentik OAuth2 access token (for example from a client-credentials grant) or a Vulnetix session JWT, sent as `Authorization: Bearer <token>`. It names its own organisation, so there is no `org_id`.

Setting both an ApiKey and a bearer token is an error. With neither, the provider warns and every request is refused.

The principal must be an **owner or admin** of the organisation. The recommended automation credential is the ApiKey of a **service account created with the admin or owner role**; a service account is a member unless it is given a role, and a member is refused with HTTP 403 on apply. A person's ApiKey, or a session from `vulnetix auth login`, works the same way when that person is an owner or admin. Keep the credential out of the configuration: pass it from your CI secret store as the environment variables above, or as sensitive variables.

An advanced configuration, with the ApiKey as variables and every provider argument:

```terraform
variable "vulnetix_org_id" {
  type        = string
  description = "The organisation UUID the ApiKey belongs to."
}

variable "vulnetix_api_key" {
  type        = string
  sensitive   = true
  description = "The ApiKey of an admin or owner service account."
}

# Advanced: every argument, with the ApiKey passed as variables. Set them with
# TF_VAR_vulnetix_org_id and TF_VAR_vulnetix_api_key, or leave api_key and
# org_id out and set VULNESIS_API_KEY and VULNESIS_ORG_ID instead.
provider "vulnesis" {
  # The console API. Defaults to $VULNESIS_ENDPOINT, then
  # https://www.vulnes.is/api/site/v1.
  endpoint = "https://www.vulnes.is/api/site/v1"

  # Sent as "Authorization: ApiKey <org_id>:<api_key>". The principal must be
  # an owner or admin; a member is refused with HTTP 403 on apply.
  org_id  = var.vulnetix_org_id
  api_key = var.vulnetix_api_key

  # Recorded as the owner of every object this provider applies, so
  # "vulnetix config apply --prune" leaves them alone.
  manager = "terraform"

  # The brand: "vulnesis" (the default) or "vulnetix", which moves the default
  # endpoint onto vulnetix.com. Defaults to $VULNESIS_BRAND, then "vulnesis".
  brand = "vulnesis"
}
```

A bearer token instead of the ApiKey:

```terraform
variable "vulnetix_token" {
  type        = string
  sensitive   = true
  description = "An Authentik OAuth2 access token or a Vulnetix session JWT, for an owner or admin."
}

# Bearer alternative to the ApiKey: an Authentik access token, for example
# from a client-credentials grant, sent as "Authorization: Bearer <token>".
# It names its own organisation, so there is no org_id. Set either token or
# api_key with org_id, never both. Leave it out and set VULNESIS_API_TOKEN to
# keep it out of the configuration.
provider "vulnesis" {
  token = var.vulnetix_token
}
```

`VULNESIS_ENDPOINT` points the provider at another API base URL, such as a staging tenant's.

## Brand

The provider speaks for Vulnesis (vulnes.is) by default: the default `endpoint` is `https://www.vulnes.is/api/site/v1`. Set `brand = "vulnetix"`, or `VULNESIS_BRAND=vulnetix`, to speak for Vulnetix (vulnetix.com) instead: the default `endpoint` becomes `https://www.vulnetix.com/api/site/v1`. Under Vulnesis a vulnetix.com host maps onto vulnes.is with its subdomain labels joined by hyphens (`www.vulnetix.com` is `www.vulnes.is`, `api.vdb.vulnetix.com` is `api-vdb.vulnes.is`). An explicit `endpoint` or `VULNESIS_ENDPOINT` always wins.

The provider reads only `VULNESIS_*` environment variables. Variables that start `VULNETIX_` are ignored without a message.

## Resources

| Resource | Kind |
|----------|------|
| [`vulnesis_agent_profile`](resources/agent_profile) | AgentProfile |
| [`vulnesis_ai_firewall_policy`](resources/ai_firewall_policy) | AiFirewallPolicy, one per tenant |
| [`vulnesis_ai_governance_list`](resources/ai_governance_list) | AiGovernanceList |
| [`vulnesis_ai_provider`](resources/ai_provider) | AiProvider |
| [`vulnesis_alert_trigger`](resources/alert_trigger) | AlertTrigger |
| [`vulnesis_api_spec_source`](resources/api_spec_source) | ApiSpecSource |
| [`vulnesis_aws_account`](resources/aws_account) | AwsAccount |
| [`vulnesis_aws_connection`](resources/aws_connection) | AwsConnection, one per tenant |
| [`vulnesis_campaign`](resources/campaign) | Campaign |
| [`vulnesis_cloud_sensors`](resources/cloud_sensors) | CloudSensors |
| [`vulnesis_compliance_target`](resources/compliance_target) | ComplianceTarget |
| [`vulnesis_crew`](resources/crew) | Crew |
| [`vulnesis_detection_rule_feed`](resources/detection_rule_feed) | DetectionRuleFeed |
| [`vulnesis_detection_rule`](resources/detection_rule) | DetectionRule |
| [`vulnesis_factory_budget`](resources/factory_budget) | FactoryBudget |
| [`vulnesis_factory_managed_org`](resources/factory_managed_org) | FactoryManagedOrg |
| [`vulnesis_factory_schedule`](resources/factory_schedule) | FactorySchedule |
| [`vulnesis_factory_settings`](resources/factory_settings) | FactorySettings, one per tenant |
| [`vulnesis_factory_trigger`](resources/factory_trigger) | FactoryTrigger |
| [`vulnesis_factory_workflow`](resources/factory_workflow) | FactoryWorkflow |
| [`vulnesis_forge_connection`](resources/forge_connection) | ForgeConnection |
| [`vulnesis_git_hub_installation`](resources/git_hub_installation) | GitHubInstallation |
| [`vulnesis_jail_exemption`](resources/jail_exemption) | JailExemption |
| [`vulnesis_jail_policy`](resources/jail_policy) | JailPolicy |
| [`vulnesis_library_item`](resources/library_item) | LibraryItem |
| [`vulnesis_log_source`](resources/log_source) | LogSource |
| [`vulnesis_guardian_subscription`](resources/guardian_subscription) | GuardianSubscription |
| [`vulnesis_malware_ioc`](resources/malware_ioc) | MalwareIoc |
| [`vulnesis_member`](resources/member) | Member, owner token |
| [`vulnesis_messaging_connection`](resources/messaging_connection) | MessagingConnection |
| [`vulnesis_messaging_route`](resources/messaging_route) | MessagingRoute |
| [`vulnesis_messaging_template`](resources/messaging_template) | MessagingTemplate |
| [`vulnesis_notification_defaults`](resources/notification_defaults) | NotificationDefaults, one per tenant |
| [`vulnesis_organization`](resources/organization) | Organization, one per tenant, owner token |
| [`vulnesis_package_firewall_policy`](resources/package_firewall_policy) | PackageFirewallPolicy, one per tenant |
| [`vulnesis_package_list`](resources/package_list) | PackageList |
| [`vulnesis_quality_gate`](resources/quality_gate) | QualityGate, one per tenant |
| [`vulnesis_registry_connection`](resources/registry_connection) | RegistryConnection |
| [`vulnesis_remediation_policy`](resources/remediation_policy) | RemediationPolicy, one per tenant |
| [`vulnesis_repository_settings`](resources/repository_settings) | RepositorySettings |
| [`vulnesis_risk_strategy`](resources/risk_strategy) | RiskStrategy |
| [`vulnesis_runtime_sensor_policy`](resources/runtime_sensor_policy) | RuntimeSensorPolicy |
| [`vulnesis_sandbox_egress_policy`](resources/sandbox_egress_policy) | SandboxEgressPolicy |
| [`vulnesis_sandbox_launch_profile`](resources/sandbox_launch_profile) | SandboxLaunchProfile |
| [`vulnesis_saved_search`](resources/saved_search) | SavedSearch |
| [`vulnesis_scanner_profile`](resources/scanner_profile) | ScannerProfile, one per tenant |
| [`vulnesis_scheduled_report`](resources/scheduled_report) | ScheduledReport |
| [`vulnesis_service_account`](resources/service_account) | ServiceAccount, owner token |
| [`vulnesis_ssvc_policy`](resources/ssvc_policy) | SsvcPolicy, one per tenant |
| [`vulnesis_suppression`](resources/suppression) | Suppression |
| [`vulnesis_tea_access_policy`](resources/tea_access_policy) | TeaAccessPolicy |
| [`vulnesis_tea_collection`](resources/tea_collection) | TeaCollection |
| [`vulnesis_tea_component`](resources/tea_component) | TeaComponent |
| [`vulnesis_tea_product`](resources/tea_product) | TeaProduct |
| [`vulnesis_tea_publication_target`](resources/tea_publication_target) | TeaPublicationTarget |
| [`vulnesis_vault_entry`](resources/vault_entry) | VaultEntry, owner token |
| [`vulnesis_vex_source`](resources/vex_source) | VexSource |
| [`vulnesis_wiz_connection`](resources/wiz_connection) | WizConnection, one per tenant |

Data sources: [`vulnesis_kinds`](data-sources/kinds), [`vulnesis_ai_models`](data-sources/ai_models), [`vulnesis_vex_statements`](data-sources/vex_statements), [`vulnesis_github_installation_repos`](data-sources/github_installation_repos),[`vulnesis_detection_rule_feed`](data-sources/detection_rule_feed) and [`vulnesis_virtual_patches`](data-sources/virtual_patches).

## Ownership and drift

Every apply is recorded with the provider's `manager` (`terraform` by default). A GitOps `vulnetix config apply --prune` only deletes objects its own manager owns, so it leaves Terraform's alone, and Terraform cannot delete an object another manager owns.

Most kinds merge a document into the stored object, so a refresh only reads the arguments you set: the server's defaults never show as a diff. Import is the exception and reads every field, except that a value equal to its schema default reads as unset.

## Secrets

A secret property is two arguments: `<name>_wo`, write-only, never in the plan or the state; and `<name>_wo_version`, a number to change when the secret should be sent again. Feed `<name>_wo` from an ephemeral variable or an ephemeral resource.

## Import

Import any object by its name (`metadata.name`); one-per-tenant kinds are named `default`:

```shell
terraform import vulnesis_quality_gate.default default
```

A name the console allowed that the name pattern does not (capitals or spaces, such as `AWS Instances`) still imports and plans: the pattern is checked only for a new name, on create or on a rename. A set argument whose server copy repeats an element exactly reads as one element. A write-only secret is never required by Terraform (the server still requires it on create), and a list's minimum size is left to the server, so an object the server holds without the secret in the configuration, or with an empty list, imports as it is. A value equal to its schema default (shown on each argument as "Schema default") imports as unset, so a configuration that leaves defaults out plans clean after an import; one that writes a default out plans a one-off no-op update.

<!-- schema generated by tfplugindocs -->
## Schema

### Optional

- `api_key` (String, Sensitive) The organisation ApiKey, sent as `Authorization: ApiKey <org_id>:<api_key>`. Use it with `org_id`. Defaults to `$VULNESIS_API_KEY`. Set either `api_key` and `org_id`, or `token`, not both. The principal must be an owner or admin of the organisation: a service account created with the admin or owner role is the recommended automation credential, and its ApiKey the recommended way to authenticate. A member is refused with HTTP 403 on apply.
- `brand` (String) The brand the provider speaks for: `vulnesis` (vulnes.is, the default) or `vulnetix` (vulnetix.com). It only changes the default `endpoint`: under `vulnesis` a vulnetix.com host maps onto vulnes.is (`www.vulnetix.com` is `www.vulnes.is`, `api.vdb.vulnetix.com` is `api-vdb.vulnes.is`); an explicit `endpoint` or `$VULNESIS_ENDPOINT` always wins. Defaults to `$VULNESIS_BRAND`, then `vulnesis`; an unrecognised environment value is `vulnesis`.
- `endpoint` (String) The Vulnetix API base URL. Defaults to `$VULNESIS_ENDPOINT`, then `https://www.vulnes.is/api/site/v1` (`https://www.vulnetix.com/api/site/v1` when `brand` is `vulnetix`).
- `manager` (String) The manager recorded as the owner of every object this provider applies. A GitOps apply with `--prune` only deletes objects it manages itself. Defaults to `terraform`.
- `org_id` (String) The organisation UUID the `api_key` belongs to. Defaults to `$VULNESIS_ORG_ID`. Required with `api_key`; not needed with `token`, which already names its organisation.
- `token` (String, Sensitive) A bearer token, sent as `Authorization: Bearer <token>`: an Authentik OAuth2 access token (for example from a client-credentials grant) or a Vulnetix session JWT. Defaults to `$VULNESIS_API_TOKEN`. Set either `token`, or `api_key` and `org_id`, not both. The principal must be an owner or admin of the organisation: a service account created with the admin or owner role is the recommended automation credential, and its ApiKey the recommended way to authenticate. A member is refused with HTTP 403 on apply.
