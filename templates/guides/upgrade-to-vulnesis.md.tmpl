---
page_title: "Upgrading from vulnetix/resolve to vulnesis/resolve"
subcategory: ""
description: |-
  Move a configuration from vulnetix/resolve and vulnetix_* resources to vulnesis/resolve and vulnesis_*, without recreating anything.
---

# Upgrading from vulnetix/resolve to vulnesis/resolve

The provider is published as `vulnesis/resolve`, on the Terraform Registry and the OpenTofu Registry, starting again at 0.0.1. `vulnetix/resolve` (1.x) is retired: its releases are withdrawn, so it installs only from a cached lock. Every resource and data source is renamed from `vulnetix_*` to `vulnesis_*`. The environment variables are renamed too, from `VULNETIX_*` to `VULNESIS_*`. The arguments, the server objects and the credential values are the same.

The provider accepts the old state: a `moved` block from `vulnetix_<kind>` to `vulnesis_<kind>` moves it without a create or a delete. That needs Terraform 1.8 or later, or OpenTofu 1.9 or later.

## Steps

1. Change the provider source and local name:

   ```terraform
   terraform {
     required_providers {
       vulnesis = {
         source  = "vulnesis/resolve"
         version = "~> 0.1"
       }
     }
   }

   provider "vulnesis" {
     # the same arguments as before
   }
   ```

2. Rename the environment variables, wherever you set them:

   | Before | After |
   |---|---|
   | `VULNETIX_API_KEY` | `VULNESIS_API_KEY` |
   | `VULNETIX_ORG_ID` | `VULNESIS_ORG_ID` |
   | `VULNETIX_API_TOKEN` | `VULNESIS_API_TOKEN` |
   | `VULNETIX_ENDPOINT` | `VULNESIS_ENDPOINT` |
   | `VULNETIX_BRAND` | `VULNESIS_BRAND` |

   The old names are ignored without a message. Version 0.0.1 of `vulnesis/resolve` still reads only the old ones; use 0.1.0 or later.

3. Rename the resources and data sources: `vulnetix_` becomes `vulnesis_` in each type, and every reference follows. For example:

   ```sh
   sed -i -E 's/\bvulnetix_([a-z0-9_]+)/vulnesis_\1/g' *.tf
   ```

   Check the diff: the expression renames any `vulnetix_` word, not only resource types.

4. Add a `moved` block for each resource. You can delete these blocks once every workspace has applied:

   ```terraform
   moved {
     from = vulnetix_quality_gate.default
     to   = vulnesis_quality_gate.default
   }
   ```

   To list the blocks from existing state:

   ```sh
   terraform state list | grep '^vulnetix_' | sed -E 's/^vulnetix_(.*)$/moved {\n  from = vulnetix_\1\n  to   = vulnesis_\1\n}\n/'
   ```

   `import` blocks only need their `to =` address renamed.

5. Run `terraform init -upgrade`, then `terraform plan`. The plan shows each resource as moved, with no create or destroy. Apply it.

Data sources hold no state, so they need only the rename.

## Not changed

- The provider's `brand` argument.
- Object names and ids on the server.
- The `x-vulnetix` schema annotations in config-schemas.
