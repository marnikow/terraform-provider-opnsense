package interfaces_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The CI VM only has wan assigned, so the test assigns a VLAN on vtnet0.
func TestAccInterfacesAssignmentResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccAssignmentResourceConfig("tfassign", -1, false),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestMatchResourceAttr("opnsense_interfaces_assignment.test", "id", regexp.MustCompile(`^opt[0-9]+$`)),
					resource.TestCheckResourceAttrPair("opnsense_interfaces_assignment.test", "device", "opnsense_interfaces_vlan.test", "device"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "description", "tfassign"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "enabled", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_type", "staticv4"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "ipv4_address", "192.0.2.1/24"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "mtu", "-1"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "block_bogons", "false"),
					resource.TestCheckResourceAttrPair("data.opnsense_interfaces_assignment.test", "device", "opnsense_interfaces_vlan.test", "device"),
					resource.TestCheckResourceAttr("data.opnsense_interfaces_assignment.test", "ipv4_address", "192.0.2.1/24"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_interfaces_assignment.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccAssignmentResourceConfig("tfassignupd", 1400, true),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "description", "tfassignupd"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "mtu", "1400"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "mss", "1360"),
					resource.TestCheckResourceAttr("opnsense_interfaces_assignment.test", "block_bogons", "true"),
				),
			},
			// Delete testing automatically occurs in TestCase (lock = false)
		},
	})
}

func testAccAssignmentResourceConfig(description string, mtu int, blockBogons bool) string {
	mss := -1
	if mtu > 0 {
		mss = mtu - 40
	}
	return fmt.Sprintf(`
resource "opnsense_interfaces_vlan" "test" {
  tag         = 3998
  device      = "vlan0.3998"
  description = "tf assignment test"
  parent      = "vtnet0"
}

resource "opnsense_interfaces_assignment" "test" {
  device       = opnsense_interfaces_vlan.test.device
  description  = %[1]q
  lock         = false
  ipv4_type    = "staticv4"
  ipv4_address = "192.0.2.1/24"
  mtu          = %[2]d
  mss          = %[3]d
  block_bogons = %[4]t
}

data "opnsense_interfaces_assignment" "test" {
  id = opnsense_interfaces_assignment.test.id
}
`, description, mtu, mss, blockBogons)
}
