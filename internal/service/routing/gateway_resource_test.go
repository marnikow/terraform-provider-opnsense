package routing_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

// The CI VM only has wan; far_gateway lets the address sit outside its subnet.
func TestAccRoutingGatewayResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.AccPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Create and Read testing
			{
				Config: testAccRoutingGatewayConfig(200, 1, -1),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_routing_gateway.test", "id"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "name", "TF_TEST_GW"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "interface", "wan"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "ip_protocol", "inet"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "gateway", "192.0.2.254"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "monitor_disable", "true"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "priority", "200"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "latency_low", "-1"),
					resource.TestCheckResourceAttr("data.opnsense_routing_gateway.test", "name", "TF_TEST_GW"),
				),
			},
			// ImportState testing
			{
				ResourceName:      "opnsense_routing_gateway.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			// Update and Read testing
			{
				Config: testAccRoutingGatewayConfig(100, 5, 300),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "priority", "100"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "weight", "5"),
					resource.TestCheckResourceAttr("opnsense_routing_gateway.test", "latency_low", "300"),
				),
			},
			// Delete testing automatically occurs in TestCase
		},
	})
}

func testAccRoutingGatewayConfig(priority, weight, latencyLow int) string {
	return fmt.Sprintf(`
resource "opnsense_routing_gateway" "test" {
  name        = "TF_TEST_GW"
  description = "tf acceptance test gateway"
  interface   = "wan"
  gateway     = "192.0.2.254"
  far_gateway = true
  priority    = %[1]d
  weight      = %[2]d
  latency_low = %[3]d
}

data "opnsense_routing_gateway" "test" {
  id = opnsense_routing_gateway.test.id
}
`, priority, weight, latencyLow)
}
