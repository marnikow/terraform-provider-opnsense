package interfaces_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The CI VM only has a single "wan" interface, so the group has one member.
func TestAccInterfacesGroupResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccGroupResourceConfig("tf_test_group", false, 0, ""),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_interfaces_group.test", "id"),
					resource.TestCheckResourceAttr("opnsense_interfaces_group.test", "name", "tf_test_group"),
					resource.TestCheckResourceAttr("opnsense_interfaces_group.test", "members.#", "1"),
					resource.TestCheckTypeSetElemAttr("opnsense_interfaces_group.test", "members.*", "wan"),
					resource.TestCheckResourceAttr("opnsense_interfaces_group.test", "no_group", "false"),
					resource.TestCheckResourceAttr("opnsense_interfaces_group.test", "sequence", "0"),
					resource.TestCheckNoResourceAttr("opnsense_interfaces_group.test", "description"),
					resource.TestCheckResourceAttr("data.opnsense_interfaces_group.test", "name", "tf_test_group"),
					resource.TestCheckTypeSetElemAttr("data.opnsense_interfaces_group.test", "members.*", "wan"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_interfaces_group.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing (rename in place)
			{
				Config: testAccGroupResourceConfig("tf_test_renamed", true, 20, "Updated group"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_interfaces_group.test", "name", "tf_test_renamed"),
					resource.TestCheckResourceAttr("opnsense_interfaces_group.test", "no_group", "true"),
					resource.TestCheckResourceAttr("opnsense_interfaces_group.test", "sequence", "20"),
					resource.TestCheckResourceAttr("opnsense_interfaces_group.test", "description", "Updated group"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccGroupResourceConfig(name string, noGroup bool, sequence int, description string) string {
	desc := ""
	if description != "" {
		desc = fmt.Sprintf("description = %q", description)
	}
	return fmt.Sprintf(`
resource "opnsense_interfaces_group" "test" {
  name     = %[1]q
  members  = ["wan"]
  no_group = %[2]t
  sequence = %[3]d
  %[4]s
}

data "opnsense_interfaces_group" "test" {
  id = opnsense_interfaces_group.test.id
}
`, name, noGroup, sequence, desc)
}
