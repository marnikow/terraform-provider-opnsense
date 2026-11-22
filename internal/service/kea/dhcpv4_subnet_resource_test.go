package kea_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccKeaDhcpv4SubnetResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccDhcpv4SubnetResourceConfig(
					"192.168.200.0/24",
					"192.168.200.100 - 192.168.200.200",
					false,
					"192.168.200.1",
					"8.8.8.8",
					"Test Kea DHCPv4 Subnet",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "subnet", "192.168.200.0/24"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "pools.*", "192.168.200.100 - 192.168.200.200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "match_client_id", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "auto_collect", "false"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "routers.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "routers.*", "192.168.200.1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "dns_servers.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "dns_servers.*", "8.8.8.8"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "description", "Test Kea DHCPv4 Subnet"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv4_subnet.test", "id"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_kea_dhcpv4_subnet.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccDhcpv4SubnetResourceConfig(
					"192.168.200.0/24",
					"192.168.200.100 - 192.168.200.150",
					false,
					"192.168.200.1",
					"8.8.8.8",
					"Test Kea DHCPv4 Subnet Updated",
				),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "pools.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_kea_dhcpv4_subnet.test", "pools.*", "192.168.200.100 - 192.168.200.150"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "description", "Test Kea DHCPv4 Subnet Updated"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccDhcpv4SubnetResourceConfig(subnet, pool string, autoCollect bool, router, dns, description string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet       = %[1]q
  pools        = [%[2]q]
  auto_collect = %[3]t
  routers      = [%[4]q]
  dns_servers  = [%[5]q]
  description  = %[6]q
}
`, subnet, pool, autoCollect, router, dns, description)
}

func TestAccKeaDhcpv4SubnetResourceDdns(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.KeaDdnsPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDhcpv4SubnetResourceDdnsConfig("ddns.example.com", 53530, "hmac-sha512", "no-check-with-dhcid"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_forward_zone", "ddns.example.com"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_reverse_zone", "201.168.192.in-addr.arpa"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_dns_server", "127.0.0.1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_dns_port", "53530"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_name", "test-key"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_algorithm", "hmac-sha512"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_override_client_update", "true"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_conflict_resolution_mode", "no-check-with-dhcid"),
					resource.TestCheckNoResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_secret_wo"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "valid_lifetime", "7200"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "classless_static_routes.#", "1"),
					resource.TestCheckResourceAttrSet("opnsense_kea_dhcpv4_subnet.test", "subnet_id"),
				),
			},
			{
				ResourceName:            "opnsense_kea_dhcpv4_subnet.test",
				ImportState:             true,
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"ddns_domain_key_secret_wo_version"},
			},
			{
				Config: testAccDhcpv4SubnetResourceDdnsConfig("ddns2.example.com", -1, "hmac-sha256", ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_forward_zone", "ddns2.example.com"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_dns_port", "-1"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_domain_key_algorithm", "hmac-sha256"),
					resource.TestCheckResourceAttr("opnsense_kea_dhcpv4_subnet.test", "ddns_conflict_resolution_mode", ""),
				),
			},
		},
	})
}

func testAccDhcpv4SubnetResourceDdnsConfig(zone string, port int, algorithm, conflictMode string) string {
	return fmt.Sprintf(`
resource "opnsense_kea_dhcpv4_subnet" "test" {
  subnet       = "192.168.201.0/24"
  pools        = ["192.168.201.100 - 192.168.201.200"]
  auto_collect = false
  description  = "Test Kea DHCPv4 Subnet DDNS"

  ddns_forward_zone             = %[1]q
  ddns_reverse_zone             = "201.168.192.in-addr.arpa"
  ddns_qualifying_suffix        = %[1]q
  ddns_dns_server               = "127.0.0.1"
  ddns_dns_port                 = %[2]d
  ddns_domain_key_name          = "test-key"
  ddns_domain_key_secret_wo         = "c2VjcmV0LXNlY3JldC1zZWNyZXQ="
  ddns_domain_key_secret_wo_version = 1
  valid_lifetime                    = 7200
  classless_static_routes = [
    { destination_network = "10.10.0.0/16", router_ip = "192.168.201.1" },
  ]
  ddns_domain_key_algorithm     = %[3]q
  ddns_override_client_update   = true
  ddns_conflict_resolution_mode = %[4]q
}
`, zone, port, algorithm, conflictMode)
}
