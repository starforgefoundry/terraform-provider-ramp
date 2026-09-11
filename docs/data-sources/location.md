---
page_title: "ramp_location Data Source - ramp"
subcategory: ""
description: |-
  Look up an existing Ramp location.
---

# ramp_location (Data Source)

Look up an existing Ramp location by ID or name. Exactly one of the two must be
set. Ramp has no name filter, so a name lookup pages through every location and
matches case-insensitively.

## Example Usage

```terraform
data "ramp_location" "hq" {
  name = "Austin, TX"
}
```

## Schema

### Optional

- `id` (String) Ramp location ID.
- `name` (String) Location name.

### Read-Only

- `entity_id` (String) Business entity this location belongs to.
