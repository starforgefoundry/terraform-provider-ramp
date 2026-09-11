---
page_title: "ramp_user Resource - ramp"
subcategory: ""
description: |-
  A person in Ramp.
---

# ramp_user (Resource)

A person in Ramp. Creating one sends an invite (or stages a draft); destroying
one deactivates them, because the Ramp API has no hard delete.

Re-adding an email that Terraform previously destroyed reactivates that same
account rather than failing on a duplicate.

`BUSINESS_OWNER` cannot be invited — Ramp only allows ownership to move in
the dashboard. An existing owner can be imported and kept at
`BUSINESS_OWNER`.

## Example Usage

```terraform
resource "ramp_user" "linda" {
  email      = "linda@example.com"
  first_name = "Linda"
  last_name  = "Gu"
  role       = "BUSINESS_USER"

  department_id = ramp_department.engineering.id
  manager_id    = ramp_user.dana.id
}
```

## Schema

### Required

- `email` (String) Work email. Ramp treats this as immutable, so changing it replaces the resource.
- `first_name` (String) First name.
- `last_name` (String) Last name.
- `role` (String) One of `AUDITOR`, `BUSINESS_ADMIN`, `BUSINESS_BOOKKEEPER`, `BUSINESS_OWNER`, `BUSINESS_USER`, `GUEST_USER`, `IT_ADMIN`.

### Optional

- `department_id` (String) ID of the user's department. Ramp cannot unset this, so leaving it out keeps whatever Ramp already has rather than clearing it.
- `location_id` (String) ID of the user's location. Same non-clearing behavior as `department_id`.
- `manager_id` (String) Ramp user ID of this user's direct manager.
- `is_manager` (Boolean) Whether Ramp treats this user as a manager.
- `is_draft` (Boolean) Create the user without sending an invite email. Flipping this to `false` on an existing draft sends the invite; a user who has already been invited cannot go back to draft.
- `scheduled_deactivation_date` (String) Date (`YYYY-MM-DD`) on which Ramp deactivates the user. Ramp rejects this for admins and owners.

### Read-Only

- `id` (String) Ramp user ID.
- `status` (String) Lifecycle status: `USER_ACTIVE`, `USER_DRAFT`, `INVITE_PENDING`, `INVITE_EXPIRED`, `USER_ONBOARDING`, `USER_INACTIVE`, or `USER_SUSPENDED`.
- `employee_id` (String) External employee identifier, set by Ramp's HRIS sync.
- `entity_id` (String) Business entity the user belongs to.
- `business_id` (String) Ramp business the user belongs to.
- `phone` (String) Phone number on file, which users set themselves.
- `custom_fields` (Map of String) Custom field values, keyed by field name.

## Import

```shell
# By Ramp user ID
terraform import ramp_user.linda bde8334e-042e-4f39-9a5d-355ae17342e6

# Or by email, which the provider resolves for you
terraform import ramp_user.linda linda@example.com
```
