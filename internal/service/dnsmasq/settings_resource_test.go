package dnsmasq_test

import (
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccDnsmasqSettingsResource tests the singleton Dnsmasq settings. Create
// is blocked, so the test starts with an import step. Dnsmasq is enabled on
// port 53053 (Unbound keeps port 53) and the last step disables it again.
func TestAccDnsmasqSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccDnsmasqSettingsDefaultConfig,
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			{
				Config:             testAccDnsmasqSettingsDefaultConfig,
				ResourceName:       "opnsense_dnsmasq_settings.test",
				ImportState:        true,
				ImportStateId:      "dnsmasq_settings",
				ImportStatePersist: true,
			},
			// Defaults
			{
				Config: testAccDnsmasqSettingsDefaultConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "id", "dnsmasq_settings"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "port", "-1"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "no_ident", "true"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "dhcp_fqdn", "true"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "dhcp_local", "true"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "dhcp_host_ping", "true"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "dhcp_default_fw_rules", "true"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "add_mac", ""),
				),
			},
			// Every field away from its default
			{
				Config: testAccDnsmasqSettingsFullConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "port", "53053"),
					resource.TestCheckTypeSetElemAttr("opnsense_dnsmasq_settings.test", "interfaces.*", "wan"),
					resource.TestCheckTypeSetElemAttr("opnsense_dnsmasq_settings.test", "dhcp_no_interfaces.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "cache_size", "2000"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "add_mac", "base64"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "dhcp_domain", "tf.test"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "dhcp_reply_delay", "2"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "dhcp_log_quiet", "true"),
					resource.TestCheckResourceAttr("data.opnsense_dnsmasq_settings.test", "port", "53053"),
					resource.TestCheckResourceAttr("data.opnsense_dnsmasq_settings.test", "dhcp_domain", "tf.test"),
				),
			},
			{
				ResourceName:      "opnsense_dnsmasq_settings.test",
				ImportState:       true,
				ImportStateId:     "dnsmasq_settings",
				ImportStateVerify: true,
			},
			// Back to the defaults (disabled)
			{
				Config: testAccDnsmasqSettingsDefaultConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "port", "-1"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "interfaces.#", "0"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_settings.test", "dhcp_domain", ""),
				),
			},
		},
	})
}

const testAccDnsmasqSettingsDefaultConfig = `
resource "opnsense_dnsmasq_settings" "test" {}
`

const testAccDnsmasqSettingsFullConfig = `
resource "opnsense_dnsmasq_settings" "test" {
  enabled                  = true
  interfaces               = ["wan"]
  strict_interface_binding = true
  port                     = 53053
  dnssec                   = true
  no_hosts                 = true
  expand_hosts             = true
  log_queries              = true
  dns_forward_max          = 1000
  cache_size               = 2000
  local_ttl                = 5
  no_ident                 = false
  strict_order             = true
  domain_needed            = true
  no_resolv                = true
  no_private_reverse       = true
  add_mac                  = "base64"
  add_subnet               = true
  strip_subnet             = true

  dhcp_no_interfaces    = ["wan"]
  dhcp_fqdn             = false
  dhcp_domain           = "tf.test"
  dhcp_local            = false
  dhcp_lease_max        = 500
  dhcp_authoritative    = true
  dhcp_default_fw_rules = false
  dhcp_reply_delay      = 2
  dhcp_enable_ra        = true
  dhcp_host_ping        = false
  dhcp_disable_ha_sync  = true
  dhcp_log_options      = false
  dhcp_log_quiet        = true
}

data "opnsense_dnsmasq_settings" "test" {
  depends_on = [opnsense_dnsmasq_settings.test]
}
`
