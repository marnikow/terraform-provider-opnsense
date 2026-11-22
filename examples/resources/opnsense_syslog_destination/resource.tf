resource "opnsense_syslog_destination" "siem" {
  transport   = "tcp4"
  hostname    = "logs.example.com"
  port        = 514
  levels      = ["info", "notice", "warn", "err", "crit", "alert", "emerg"]
  rfc5424     = true
  description = "SIEM"
}
