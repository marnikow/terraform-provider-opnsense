import {
  to = opnsense_dnsmasq_settings.settings
  id = "dnsmasq_settings"
}

# DNS on 127.0.0.1:53053 only for local names (Unbound forwards to it), DHCP on.
resource "opnsense_dnsmasq_settings" "settings" {
  enabled            = true
  interfaces         = ["lan", "opt1"]
  port               = 53053
  no_resolv          = true
  no_private_reverse = true
  domain_needed      = true

  dhcp_domain        = "home.example"
  dhcp_authoritative = true
}
