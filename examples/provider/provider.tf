terraform {
  required_providers {
    ramp = {
      source  = "starforgefoundry/ramp"
      version = "~> 0.1"
    }
  }
}

# Credentials come from RAMP_CLIENT_ID / RAMP_CLIENT_SECRET when omitted.
provider "ramp" {
  client_id     = var.ramp_client_id
  client_secret = var.ramp_client_secret
}
