import {
  to = opnsense_mdns_repeater_settings.settings
  id = "mdns_repeater_settings"
}

resource "opnsense_mdns_repeater_settings" "settings" {
  enabled    = true
  interfaces = ["opt3", "opt6"]
}
