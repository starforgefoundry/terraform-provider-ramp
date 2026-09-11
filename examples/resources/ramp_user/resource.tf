resource "ramp_department" "engineering" {
  name = "Engineering"
}

data "ramp_location" "hq" {
  name = "Austin, TX"
}

resource "ramp_user" "linda" {
  email      = "linda@example.com"
  first_name = "Linda"
  last_name  = "Gu"
  role       = "BUSINESS_USER"

  department_id = ramp_department.engineering.id
  location_id   = data.ramp_location.hq.id
  manager_id    = ramp_user.dana.id
}

resource "ramp_user" "dana" {
  email      = "dana@example.com"
  first_name = "Dana"
  last_name  = "Reyes"
  role       = "BUSINESS_ADMIN"
  is_manager = true
}

# Prepare the account now, send the invite by flipping is_draft to false.
resource "ramp_user" "new_hire" {
  email      = "sam@example.com"
  first_name = "Sam"
  last_name  = "Okafor"
  role       = "BUSINESS_USER"
  is_draft   = true
}
