package dnsmasq_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDnsmasqOptionResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.DnsmasqPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: `
resource "opnsense_dnsmasq_option" "test" {
  value = "192.0.2.1"
}
`,
				ExpectError: regexp.MustCompile(`Exactly one of these attributes must be configured`),
			},
			{
				Config: testAccDnsmasqOptionConfig("192.0.2.1", "01:04:ac:14:15:32", false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_dnsmasq_option.dns", "id"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.dns", "type", "set"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.dns", "option", "6"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.dns", "option6", ""),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.dns", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.dns", "value", "192.0.2.1"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.search", "value", "tf.test,example.test"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.vendor", "value", "01:04:ac:14:15:32"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.vendor", "force", "false"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.vendor", "tags.#", "1"),
					resource.TestCheckTypeSetElemAttrPair("opnsense_dnsmasq_option.vendor", "tags.*", "opnsense_dnsmasq_tag.test", "id"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.match", "type", "match"),
					resource.TestCheckResourceAttrPair("opnsense_dnsmasq_option.match", "set_tag", "opnsense_dnsmasq_tag.test", "id"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.dns6", "option6", "23"),
					resource.TestCheckResourceAttr("data.opnsense_dnsmasq_option.vendor", "description", "tf test option 43"),
				),
			},
			{
				ResourceName:      "opnsense_dnsmasq_option.vendor",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "opnsense_dnsmasq_option.match",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDnsmasqOptionConfig("192.0.2.1,192.0.2.2", "01:04:ac:14:15:33", true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.dns", "value", "192.0.2.1,192.0.2.2"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.vendor", "value", "01:04:ac:14:15:33"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_option.vendor", "force", "true"),
				),
			},
		},
	})
}

func testAccDnsmasqOptionConfig(dns string, vendor string, force bool) string {
	return fmt.Sprintf(`
resource "opnsense_dnsmasq_tag" "test" {
  tag = "tfoption"
}

resource "opnsense_dnsmasq_option" "dns" {
  option    = "6"
  interface = "wan"
  value     = %[1]q
}

resource "opnsense_dnsmasq_option" "ntp" {
  option    = "42"
  interface = "wan"
  value     = "192.0.2.1"
}

resource "opnsense_dnsmasq_option" "search" {
  option    = "119"
  interface = "wan"
  value     = "tf.test,example.test"
}

resource "opnsense_dnsmasq_option" "vendor" {
  option      = "43"
  interface   = "wan"
  tags        = [opnsense_dnsmasq_tag.test.id]
  value       = %[2]q
  force       = %[3]t
  description = "tf test option 43"
}

resource "opnsense_dnsmasq_option" "match" {
  type    = "match"
  option  = "60"
  set_tag = opnsense_dnsmasq_tag.test.id
  value   = "ubnt"
}

resource "opnsense_dnsmasq_option" "dns6" {
  option6   = "23"
  interface = "wan"
  value     = "[2001:db8::53]"
}

data "opnsense_dnsmasq_option" "vendor" {
  id = opnsense_dnsmasq_option.vendor.id
}
`, dns, vendor, force)
}
