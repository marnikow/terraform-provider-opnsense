package syslog_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The destination stays disabled so the CI VM does not try to reach it.
func TestAccSyslogDestinationResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSyslogDestinationConfig(514, `["info"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_syslog_destination.test", "id"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "transport", "udp4"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "levels.#", "1"),
					resource.TestCheckResourceAttr("data.opnsense_syslog_destination.test", "hostname", "192.0.2.10"),
				),
			},
			{
				ResourceName:      "opnsense_syslog_destination.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSyslogDestinationConfig(1514, `["info", "err"]`),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "port", "1514"),
					resource.TestCheckResourceAttr("opnsense_syslog_destination.test", "levels.#", "2"),
				),
			},
		},
	})
}

func testAccSyslogDestinationConfig(port int, levels string) string {
	return fmt.Sprintf(`
resource "opnsense_syslog_destination" "test" {
  enabled     = false
  hostname    = "192.0.2.10"
  port        = %d
  levels      = %s
  description = "tf acceptance test destination"
}

data "opnsense_syslog_destination" "test" {
  id = opnsense_syslog_destination.test.id
}
`, port, levels)
}

func TestAccSyslogSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccSyslogSettingsConfig(31),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			{
				Config:             testAccSyslogSettingsConfig(31),
				ResourceName:       "opnsense_syslog_settings.test",
				ImportState:        true,
				ImportStateId:      "syslog_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccSyslogSettingsConfig(32),
				Check:  resource.TestCheckResourceAttr("opnsense_syslog_settings.test", "max_preserve", "32"),
			},
			{
				Config: testAccSyslogSettingsConfig(31),
				Check:  resource.TestCheckResourceAttr("opnsense_syslog_settings.test", "max_preserve", "31"),
			},
		},
	})
}

func testAccSyslogSettingsConfig(maxPreserve int) string {
	return fmt.Sprintf(`
resource "opnsense_syslog_settings" "test" {
  max_preserve = %d
}
`, maxPreserve)
}
