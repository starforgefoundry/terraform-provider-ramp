---
page_title: "ramp_department Resource - ramp"
subcategory: ""
description: |-
  A Ramp department.
---

# ramp_department (Resource)

A Ramp department. The Ramp API cannot delete departments, so destroying this
resource only drops it from state and emits a warning.

## Example Usage

```terraform
resource "ramp_department" "engineering" {
  name = "Engineering"
}
```

## Schema

### Required

- `name` (String) Department name.

### Read-Only

- `id` (String) Ramp department ID.

## Import

```shell
terraform import ramp_department.engineering 2d68eb67-f6eb-4284-8683-7d530c77a5a6
```
