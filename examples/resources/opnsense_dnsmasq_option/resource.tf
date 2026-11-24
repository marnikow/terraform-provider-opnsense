# DNS (6), NTP (42) and domain search (119) for the lan interface.
resource "opnsense_dnsmasq_option" "lan_dns" {
  option    = "6"
  interface = "lan"
  value     = "192.168.1.1"
}

resource "opnsense_dnsmasq_option" "lan_ntp" {
  option    = "42"
  interface = "lan"
  value     = "192.168.1.1"
}

resource "opnsense_dnsmasq_option" "lan_search" {
  option    = "119"
  interface = "lan"
  value     = "lan.home.example,home.example"
}

# Vendor specific (43) as hex: sub-option 1, 4 bytes, 172.20.21.50.
resource "opnsense_dnsmasq_option" "unifi" {
  option      = "43"
  interface   = "lan"
  value       = "01:04:ac:14:15:32"
  force       = true
  description = "UniFi controller"
}
