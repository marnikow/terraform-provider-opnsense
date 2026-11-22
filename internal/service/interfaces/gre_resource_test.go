package interfaces_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The CI VM only has the wan interface assigned.
func TestAccInterfacesGreResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccGreResourceConfig("wan", 31, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_interfaces_gre.test", "id"),
					resource.TestMatchResourceAttr("opnsense_interfaces_gre.test", "device", regexp.MustCompile(`^gre[0-9]+$`)),
					resource.TestCheckResourceAttr("opnsense_interfaces_gre.test", "local_address", "wan"),
					resource.TestCheckResourceAttr("opnsense_interfaces_gre.test", "remote_address", "192.0.2.2"),
					resource.TestCheckResourceAttr("opnsense_interfaces_gre.test", "tunnel_local_address", "10.255.255.1"),
					resource.TestCheckResourceAttr("opnsense_interfaces_gre.test", "tunnel_remote_address", "10.255.255.0"),
					resource.TestCheckResourceAttr("opnsense_interfaces_gre.test", "tunnel_remote_net", "31"),
					resource.TestCheckNoResourceAttr("opnsense_interfaces_gre.test", "description"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_gre.test", "device", "opnsense_interfaces_gre.test", "device"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_interfaces_gre.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing (local address as a plain IP; device name is kept)
			{
				Config: testAccGreResourceConfig("192.0.2.1", 32, "Updated GRE"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_gre.test", "local_address", "192.0.2.1"),
					resource.TestCheckResourceAttr("opnsense_interfaces_gre.test", "tunnel_remote_net", "32"),
					resource.TestCheckResourceAttr("opnsense_interfaces_gre.test", "description", "Updated GRE"),
					resource.TestMatchResourceAttr("opnsense_interfaces_gre.test", "device", regexp.MustCompile(`^gre[0-9]+$`)),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccGreResourceConfig(localAddress string, remoteNet int, description string) string {
	desc := ""
	if description != "" {
		desc = fmt.Sprintf("description = %q", description)
	}
	return fmt.Sprintf(`
resource "opnsense_interfaces_gre" "test" {
  local_address         = %[1]q
  remote_address        = "192.0.2.2"
  tunnel_local_address  = "10.255.255.1"
  tunnel_remote_address = "10.255.255.0"
  tunnel_remote_net     = %[2]d
  %[3]s
}

data "opnsense_interfaces_gre" "test" {
  id = opnsense_interfaces_gre.test.id
}
`, localAddress, remoteNet, desc)
}
