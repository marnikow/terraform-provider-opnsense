package mdnsrepeater_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccMdnsRepeaterSettingsResource tests the singleton mDNS repeater
// settings. Create is blocked, so the test starts with an import step. The
// repeater stays disabled (the CI VM only has wan, and the daemon needs two
// interfaces). Skips when os-mdns-repeater is not installed.
func TestAccMdnsRepeaterSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PluginPreCheck(t, "os-mdns-repeater", "/api/mdnsrepeater/settings/get") },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccMdnsRepeaterSettingsConfig(false, `[]`),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			{
				Config:             testAccMdnsRepeaterSettingsConfig(false, `[]`),
				ResourceName:       "opnsense_mdns_repeater_settings.test",
				ImportState:        true,
				ImportStateId:      "mdns_repeater_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccMdnsRepeaterSettingsConfig(false, `[]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_mdns_repeater_settings.test", "id", "mdns_repeater_settings"),
					resource.TestCheckResourceAttr("opnsense_mdns_repeater_settings.test", "enabled", "false"),
					resource.TestCheckResourceAttr("opnsense_mdns_repeater_settings.test", "enable_carp", "false"),
					resource.TestCheckTypeSetElemAttr("opnsense_mdns_repeater_settings.test", "interfaces.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_mdns_repeater_settings.test", "blocklist.#", "0"),
				),
			},
			{
				ResourceName:      "opnsense_mdns_repeater_settings.test",
				ImportState:       true,
				ImportStateId:     "mdns_repeater_settings",
				ImportStateVerify: true,
			},
			{
				Config: testAccMdnsRepeaterSettingsConfig(true, `["192.0.2.0/24", "198.51.100.7/32"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_mdns_repeater_settings.test", "enable_carp", "true"),
					resource.TestCheckResourceAttr("opnsense_mdns_repeater_settings.test", "blocklist.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_mdns_repeater_settings.test", "blocklist.*", "198.51.100.7/32"),
				),
			},
			{
				Config: testAccMdnsRepeaterSettingsConfig(false, `[]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_mdns_repeater_settings.test", "enable_carp", "false"),
					resource.TestCheckResourceAttr("opnsense_mdns_repeater_settings.test", "blocklist.#", "0"),
				),
			},
		},
	})
}

func testAccMdnsRepeaterSettingsConfig(carp bool, blocklist string) string {
	return fmt.Sprintf(`
resource "opnsense_mdns_repeater_settings" "test" {
  enabled     = false
  enable_carp = %t
  interfaces  = ["wan"]
  blocklist   = %s
}

data "opnsense_mdns_repeater_settings" "test" {
  depends_on = [opnsense_mdns_repeater_settings.test]
}
`, carp, blocklist)
}
