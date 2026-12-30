---
page_title: "Ramp Provider"
subcategory: ""
description: |-
  Manage people, departments, locations, and funds in Ramp.
---

# Ramp Provider

Manages people in [Ramp](https://ramp.com) through the
[Developer API](https://docs.ramp.com/developer-api/v1/overview/introduction).
Inviting a user, changing their role or reporting line, scheduling their
offboarding, and deactivating them are all declarative.

## Ramp app setup

1. In Ramp, go to **Settings → Developer API** and create an app.
2. Under **Grant types**, enable **Client credentials**.
3. Grant the scopes the provider needs:
   `users:read`, `users:write`, `departments:read`, `departments:write`,
   `locations:read`, `locations:write`, `funds:read`, `funds:write`. Narrow this with the provider's
   `scopes` argument if your app grants fewer — the token request fails if
   you ask for a scope the app does not have.
4. Copy the client ID and secret.

## Example Usage

```terraform
terraform {
  required_providers {
    ramp = {
      source  = "starforgefoundry/ramp"
      version = "~> 0.1"
    }
  }
}

provider "ramp" {
  client_id     = var.ramp_client_id
  client_secret = var.ramp_client_secret
}

resource "ramp_user" "linda" {
  email      = "linda@example.com"
  first_name = "Linda"
  last_name  = "Gu"
  role       = "BUSINESS_USER"
}
```

## Schema

### Optional

- `client_id` (String) OAuth client ID of a Ramp app with the client-credentials grant enabled. Falls back to `RAMP_CLIENT_ID`.
- `client_secret` (String, Sensitive) OAuth client secret for the same app. Falls back to `RAMP_CLIENT_SECRET`.
- `base_url` (String) API root. Defaults to `https://api.ramp.com`; use `https://demo-api.ramp.com` for the sandbox. Falls back to `RAMP_BASE_URL`.
- `scopes` (List of String) OAuth scopes to request. Defaults to every scope this provider can use.

## What the Ramp API cannot do

- **No hard delete.** Destroying a `ramp_user` deactivates them; destroying a
  `ramp_department` or `ramp_location` only drops it from state.
- **Fund ownership is dashboard-only.** Changing `owner_id` on a `ramp_fund`
  terminates the fund and creates a new one.
- **Email is immutable.** Changing `email` replaces the resource, which
  deactivates the old account and invites the new address.
- **Custom fields and `employee_id` are read-only.** Ramp's HRIS sync owns them.
- **Department and location cannot be cleared.** Ramp's PATCH rejects a null
  for either, so omitting them leaves whatever Ramp has.
- **Ownership is dashboard-only.** `BUSINESS_OWNER` can be imported but not
  invited or assigned.
- **One email can map to several user records.** Abandoned invites linger as
  suspended users; lookups skip those and error if an email still resolves to
  more than one live record.
