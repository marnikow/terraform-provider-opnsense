resource "opnsense_system_tunable" "unsupported_sfp" {
  tunable     = "hw.ix.unsupported_sfp"
  value       = "1"
  description = "Allow unsupported SFP modules"
}
