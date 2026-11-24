package dnsmasq_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// TestAccDnsmasqRangeResource uses TEST-NET addresses that match no
// interface, and DnsmasqPreCheck turns DHCP off on wan, so nothing is served.
func TestAccDnsmasqRangeResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.DnsmasqPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDnsmasqRangeConfig(86400, "range", 10),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_dnsmasq_range.v4", "id"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "start_address", "192.0.2.100"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "end_address", "192.0.2.200"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "subnet_mask", "255.255.255.0"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "lease_time", "86400"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "domain_type", "range"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "mode", ""),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "prefix_length", "-1"),
					resource.TestCheckResourceAttrPair("opnsense_dnsmasq_range.v4", "set_tag", "opnsense_dnsmasq_tag.test", "id"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.static", "mode", "static"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.static", "end_address", ""),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v6", "constructor", "wan"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v6", "ra_mode.#", "2"),
					resource.TestCheckTypeSetElemAttr("opnsense_dnsmasq_range.v6", "ra_mode.*", "ra-names"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v6", "ra_interval", "10"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v6", "ra_mtu", "-1"),
					resource.TestCheckResourceAttr("data.opnsense_dnsmasq_range.v4", "domain", "v4.tf.test"),
				),
			},
			{
				ResourceName:      "opnsense_dnsmasq_range.v4",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				ResourceName:      "opnsense_dnsmasq_range.v6",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDnsmasqRangeConfig(3600, "interface", 20),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "lease_time", "3600"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "domain_type", "interface"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v4", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_range.v6", "ra_interval", "20"),
				),
			},
		},
	})
}

func testAccDnsmasqRangeConfig(leaseTime int, domainType string, raInterval int) string {
	iface := ""
	if domainType == "interface" {
		iface = "wan"
	}
	return fmt.Sprintf(`
resource "opnsense_dnsmasq_tag" "test" {
  tag = "tfrange"
}

resource "opnsense_dnsmasq_range" "v4" {
  interface     = %[4]q
  set_tag       = opnsense_dnsmasq_tag.test.id
  start_address = "192.0.2.100"
  end_address   = "192.0.2.200"
  subnet_mask   = "255.255.255.0"
  lease_time    = %[1]d
  domain_type   = %[2]q
  domain        = "v4.tf.test"
  description   = "tf test v4 range"
}

resource "opnsense_dnsmasq_range" "static" {
  start_address = "198.51.100.1"
  mode          = "static"
  description   = "tf test static range"
}

resource "opnsense_dnsmasq_range" "v6" {
  interface          = "wan"
  constructor        = "wan"
  start_address      = "::1000"
  end_address        = "::2000"
  prefix_length      = 64
  lease_time         = 4000
  domain_type        = "interface"
  domain             = "v6.tf.test"
  ra_mode            = ["slaac", "ra-names"]
  ra_priority        = "high"
  ra_interval        = %[3]d
  ra_router_lifetime = 30
  disable_ha_sync    = true
  description        = "tf test v6 range"
}

data "opnsense_dnsmasq_range" "v4" {
  id = opnsense_dnsmasq_range.v4.id
}
`, leaseTime, domainType, raInterval, iface)
}
