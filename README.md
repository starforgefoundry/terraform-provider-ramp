# terraform-provider-ramp

OpenTofu / Terraform provider for [Ramp](https://ramp.com). Manages people,
departments, and locations through the Ramp Developer API v1.

| resource / data source | create | read | update | delete |
| ---------------------- | ------ | ---- | ------ | ------ |
| `ramp_user`            | invite (or draft) | yes | yes | deactivate |
| `ramp_department`      | yes    | yes  | rename | state only |
| `ramp_location`        | yes    | yes  | yes    | state only |
| `data.ramp_user`       | by id or email    |||
| `data.ramp_department` | by id or name     |||
| `data.ramp_location`   | by id or name     |||

Ramp's API has no delete endpoint for any of these. Destroying a `ramp_user`
deactivates them; destroying a department or location only forgets it.

## Usage

```hcl
provider "ramp" {
  client_id     = var.ramp_client_id     # or RAMP_CLIENT_ID
  client_secret = var.ramp_client_secret # or RAMP_CLIENT_SECRET
}

resource "ramp_user" "linda" {
  email      = "linda@example.com"
  first_name = "Linda"
  last_name  = "Gu"
  role       = "BUSINESS_USER"
}
```

Full docs live in [`docs/`](docs/); runnable snippets in
[`examples/`](examples/).

## Ramp app setup

Settings → Developer API → create an app, enable the **client credentials**
grant, and grant `users:read`, `users:write`, `departments:read`,
`departments:write`, `locations:read`, `locations:write`. Requesting a scope
the app was not granted fails the token exchange, so narrow the provider's
`scopes` argument if you grant fewer.

Point `base_url` at `https://demo-api.ramp.com` to work against the sandbox.

## Development

```bash
go build ./...
go test ./...
```

From the parent `staff` repo, `mise run setup` builds this provider into the
repo-local filesystem mirror so `tofu init` can install it without a registry.

The unit tests run the client against an `httptest` server — no Ramp
credentials needed.
