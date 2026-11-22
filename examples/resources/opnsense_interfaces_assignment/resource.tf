# Static IPv4 with an IPv6 prefix tracked from the WAN interface.
resource "opnsense_interfaces_assignment" "lan" {
  device           = "vlan0.10.21"
  description      = "vlan21Management"
  ipv4_type        = "staticv4"
  ipv4_address     = "172.20.21.1/24"
  ipv6_type        = "idassoc6"
  track6_interface = "wan"
  track6_prefix_id = "0x1"
}

# DHCPv4/DHCPv6 WAN with a /56 prefix delegation.
resource "opnsense_interfaces_assignment" "wan" {
  device                = "vlan0.25.200"
  description           = "WAN"
  block_private         = true
  ipv4_type             = "dhcp"
  dhcp_vlan_priority    = 7
  ipv6_type             = "dhcp6"
  dhcp6_ia_pd_len       = "8"
  dhcp6_ia_pd_send_hint = true
  dhcp6_prefix_only     = true
  dhcp6_vlan_priority   = 7
}
