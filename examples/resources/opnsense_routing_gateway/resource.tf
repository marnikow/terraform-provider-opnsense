# Dynamic (DHCP) upstream gateway with monitoring.
resource "opnsense_routing_gateway" "wan_dhcp" {
  name                = "WAN_DHCP"
  interface           = "wan"
  default_gateway     = true
  monitor_disable     = false
  monitor             = "9.9.9.9"
  monitor_kill_states = true
  priority            = 50
}

# Static gateway at the far end of a GRE tunnel.
resource "opnsense_routing_gateway" "lte" {
  name      = "GRE_LTE"
  interface = "opt10"
  gateway   = "100.127.125.128"
  priority  = 100
}
