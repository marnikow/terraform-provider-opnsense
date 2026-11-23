package dyndns_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// Skips when os-ddclient is not installed (the CI VM runs a stock image).
func TestAccDyndnsAccountResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.DyndnsPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDyndnsAccountConfig("tf test account", 1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_dyndns_account.test", "id"),
					resource.TestCheckResourceAttr("opnsense_dyndns_account.test", "service", "custom"),
					resource.TestCheckResourceAttr("opnsense_dyndns_account.test", "check_ip", "web_icanhazip"),
					resource.TestCheckNoResourceAttr("opnsense_dyndns_account.test", "password_wo"),
					resource.TestCheckResourceAttr("data.opnsense_dyndns_account.test", "description", "tf test account"),
				),
			},
			{
				ResourceName:            "opnsense_dyndns_account.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password_wo_version"},
			},
			{
				Config: testAccDyndnsAccountConfig("tf test account updated", 2),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dyndns_account.test", "description", "tf test account updated"),
					resource.TestCheckResourceAttr("opnsense_dyndns_account.test", "password_wo_version", "2"),
				),
			},
		},
	})
}

func testAccDyndnsAccountConfig(description string, passwordVersion int) string {
	return fmt.Sprintf(`
resource "opnsense_dyndns_account" "test" {
  enabled             = false
  service             = "custom"
  protocol            = "dyndns2"
  server              = "dyndns.example.com"
  check_ip            = "web_icanhazip"
  username            = "tf-test"
  password_wo         = "tf-test-password-%[2]d"
  password_wo_version = %[2]d
  hostnames           = ["tf-test.example.com"]
  description         = %[1]q
}

data "opnsense_dyndns_account" "test" {
  id = opnsense_dyndns_account.test.id
}
`, description, passwordVersion)
}

func TestAccDyndnsSettingsResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.DyndnsPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccDyndnsSettingsConfig(300),
				ExpectError: regexp.MustCompile("Cannot Create Singleton Resource"),
			},
			{
				Config:             testAccDyndnsSettingsConfig(300),
				ResourceName:       "opnsense_dyndns_settings.test",
				ImportState:        true,
				ImportStateId:      "dyndns_settings",
				ImportStatePersist: true,
			},
			{
				Config: testAccDyndnsSettingsConfig(301),
				Check:  resource.TestCheckResourceAttr("opnsense_dyndns_settings.test", "daemon_delay", "301"),
			},
			{
				Config: testAccDyndnsSettingsConfig(300),
				Check:  resource.TestCheckResourceAttr("opnsense_dyndns_settings.test", "daemon_delay", "300"),
			},
		},
	})
}

func testAccDyndnsSettingsConfig(delay int) string {
	return fmt.Sprintf(`
resource "opnsense_dyndns_settings" "test" {
  enabled      = false
  daemon_delay = %d
}
`, delay)
}
