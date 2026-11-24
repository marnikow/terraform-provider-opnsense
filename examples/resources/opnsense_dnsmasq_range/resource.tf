# DHCPv4 range; leases are registered in DNS under the range's domain.
resource "opnsense_dnsmasq_range" "lan_v4" {
  interface     = "lan"
  start_address = "192.168.1.100"
  end_address   = "192.168.1.199"
  lease_time    = 86400
  domain_type   = "interface"
  domain        = "lan.home.example"
  description   = "LAN"
}

# DHCPv6 range on the prefix tracked by the lan interface.
resource "opnsense_dnsmasq_range" "lan_v6" {
  interface     = "lan"
  constructor   = "lan"
  start_address = "::1000"
  end_address   = "::2000"
  lease_time    = 4000
  domain_type   = "interface"
  domain        = "lan.home.example"
  ra_mode       = ["slaac", "ra-names"]
  description   = "LAN v6"
}
