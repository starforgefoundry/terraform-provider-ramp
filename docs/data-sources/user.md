---
page_title: "ramp_user Data Source - ramp"
subcategory: ""
description: |-
  Look up an existing Ramp user.
---

# ramp_user (Data Source)

Look up an existing Ramp user by ID or email. Exactly one of the two must be set.

## Example Usage

```terraform
data "ramp_user" "cfo" {
  email = "cfo@example.com"
}
```

## Schema

### Optional

- `id` (String) Ramp user ID.
- `email` (String) Work email.

### Read-Only

- `first_name`, `last_name`, `role`, `status` (String)
- `department_id`, `location_id`, `manager_id`, `entity_id`, `business_id`, `employee_id`, `phone` (String)
- `scheduled_deactivation_date` (String)
- `is_manager`, `is_draft` (Boolean)
- `custom_fields` (Map of String)
