import {
  to = opnsense_syslog_settings.settings
  id = "syslog_settings"
}

resource "opnsense_syslog_settings" "settings" {
  enabled      = true
  log_local    = true
  max_preserve = 31
}
