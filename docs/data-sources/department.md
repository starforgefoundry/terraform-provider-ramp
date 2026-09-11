---
page_title: "ramp_department Data Source - ramp"
subcategory: ""
description: |-
  Look up an existing Ramp department.
---

# ramp_department (Data Source)

Look up an existing Ramp department by ID or name. Exactly one of the two must
be set. Ramp has no name filter, so a name lookup pages through every
department and matches case-insensitively.

## Example Usage

```terraform
data "ramp_department" "engineering" {
  name = "Engineering"
}
```

## Schema

### Optional

- `id` (String) Ramp department ID.
- `name` (String) Department name.
