variable "desec_token" {
  type      = string
  sensitive = true
}

resource "opnsense_dyndns_account" "desec" {
  service     = "desec-v4"
  username    = "home.dedyn.io"
  hostnames   = ["home.dedyn.io"]
  check_ip    = "web_akamai"
  interface   = "wan"
  description = "deSEC"

  # Write-only: bump the version to send a new token.
  password_wo         = var.desec_token
  password_wo_version = 1
}
