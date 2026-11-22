package system_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// net.inet.ip.random_id = 1 is the OPNsense default, so applying it is harmless.
func TestAccSystemTunableResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccSystemTunableConfig("tf test tunable"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_system_tunable.test", "id"),
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "tunable", "net.inet.ip.random_id"),
					resource.TestCheckResourceAttr("opnsense_system_tunable.test", "value", "1"),
					resource.TestCheckResourceAttr("data.opnsense_system_tunable.test", "tunable", "net.inet.ip.random_id"),
				),
			},
			{
				ResourceName:      "opnsense_system_tunable.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccSystemTunableConfig("tf test tunable updated"),
				Check:  resource.TestCheckResourceAttr("opnsense_system_tunable.test", "description", "tf test tunable updated"),
			},
		},
	})
}

func testAccSystemTunableConfig(description string) string {
	return fmt.Sprintf(`
resource "opnsense_system_tunable" "test" {
  tunable     = "net.inet.ip.random_id"
  value       = "1"
  description = %q
}

data "opnsense_system_tunable" "test" {
  id = opnsense_system_tunable.test.id
}
`, description)
}
