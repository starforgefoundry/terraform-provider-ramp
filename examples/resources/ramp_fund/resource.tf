resource "ramp_fund" "staff" {
  display_name = "Staff"
  owner_id     = ramp_user.linda.id
  shareable    = true
  member_ids   = [ramp_user.linda.id, ramp_user.sam.id]

  limit    = 50000 # $500.00
  interval = "MONTHLY"
}
