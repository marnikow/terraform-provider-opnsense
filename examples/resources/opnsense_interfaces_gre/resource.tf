resource "opnsense_interfaces_gre" "lte" {
  local_address         = "lan"
  remote_address        = "172.20.21.4"
  tunnel_local_address  = "100.127.125.129"
  tunnel_remote_address = "100.127.125.128"
  tunnel_remote_net     = 31
  description           = "GRE to LTE router"
}

# Assign the tunnel device to an interface.
resource "opnsense_interfaces_assignment" "lte" {
  device      = opnsense_interfaces_gre.lte.device
  description = "gre0LTE"
  mtu         = 1400
  mss         = 1360
}
