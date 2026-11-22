resource "opnsense_interfaces_group" "wan_interfaces" {
  name    = "WAN_Interfaces"
  members = ["wan", "opt1"]
}
