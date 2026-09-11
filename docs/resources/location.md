---
page_title: "ramp_location Resource - ramp"
subcategory: ""
description: |-
  A Ramp location.
---

# ramp_location (Resource)

A Ramp location. The Ramp API cannot delete locations, so destroying this
resource only drops it from state and emits a warning.

## Example Usage

```terraform
resource "ramp_location" "austin" {
  name = "Austin, TX"
}
```

## Schema

### Required

- `name` (String) Location name.

### Optional

- `entity_id` (String) Business entity this location belongs to. Changing it also moves the users assigned here.

### Read-Only

- `id` (String) Ramp location ID.

## Import

```shell
terraform import ramp_location.austin f4efe11c-221f-4b49-a1e4-33eaf96a49ee
```
