---
page_title: "ramp_fund Resource - ramp"
subcategory: ""
description: |-
  A Ramp fund.
---

# ramp_fund (Resource)

A Ramp fund. Destroying one terminates it permanently. Restrictions that
this resource does not expose, such as vendors and categories, keep their values
in Ramp.

## Example Usage

```terraform
resource "ramp_fund" "staff" {
  display_name = "Staff"
  owner_id     = ramp_user.linda.id
  shareable    = true
  member_ids   = [ramp_user.linda.id, ramp_user.sam.id]

  limit    = 50000 # $500.00
  interval = "MONTHLY"
}
```

## Schema

### Required

- `display_name` (String) Fund name.
- `interval` (String) Period after which the limit resets. One of: `ANNUAL`, `DAILY`, `MONTHLY`, `QUARTERLY`, `TERTIARY`, `TOTAL`, `WEEKLY`, `YEARLY`.
- `limit` (Number) Limit per interval in the smallest unit of the currency, such as cents.
- `member_ids` (Set of String) Ramp user IDs of everyone who can spend from the fund.

### Optional

- `currency_code` (String) ISO 4217 currency of the limit. Defaults to `USD`.
- `owner_id` (String) Ramp user ID of the owner. Required to create a fund. The Ramp API cannot transfer ownership, so changing it replaces the fund. Leave it out to keep the owner of an imported fund.
- `physical_card` (Boolean) Whether members can link their physical card. Defaults to `true`.
- `reimbursements` (Boolean) Whether members can submit reimbursements. Defaults to `true`.
- `shareable` (Boolean) Whether the fund can have more than one member. Defaults to `false`.
- `spend_program_id` (String) ID of the spend program that the fund belongs to. Leaving it out detaches the fund.
- `virtual_card` (Boolean) Whether members can link virtual cards. Defaults to `true`.

### Read-Only

- `id` (String) Ramp fund ID.

## Import

```shell
terraform import ramp_fund.staff 2d68eb67-f6eb-4284-8683-7d530c77a5a6
```
