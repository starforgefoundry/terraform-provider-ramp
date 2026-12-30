# terraform-provider-ramp

OpenTofu / Terraform provider for [Ramp](https://ramp.com). Manages people,
departments, locations, and funds through the Ramp Developer API v1.

| resource / data source | create | read | update | delete |
| ---------------------- | ------ | ---- | ------ | ------ |
| `ramp_user`            | invite (or draft) | yes | yes | deactivate |
| `ramp_department`      | yes    | yes  | rename | state only |
| `ramp_location`        | yes    | yes  | yes    | state only |
| `ramp_fund`            | yes    | yes  | yes    | terminate |
| `data.ramp_user`       | by id or email    |||
| `data.ramp_department` | by id or name     |||
| `data.ramp_location`   | by id or name     |||

Ramp's API has no delete endpoint for people, departments, or locations.
Destroying a `ramp_user` deactivates them; destroying a department or location
only forgets it. Destroying a `ramp_fund` terminates it permanently.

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
`departments:write`, `locations:read`, `locations:write`, `funds:read`,
`funds:write`. Requesting a scope
the app was not granted fails the token exchange, so narrow the provider's
`scopes` argument if you grant fewer.

Point `base_url` at `https://demo-api.ramp.com` to work against the sandbox.

## Development

```bash
go build ./...
go test ./...
```

The unit tests run the client against an `httptest` server — no Ramp
credentials needed.
