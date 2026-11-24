package dnsmasq_test

import (
	"fmt"
	"testing"

	"github.com/browningluke/terraform-provider-opnsense/internal/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDnsmasqTagResource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.DnsmasqPreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDnsmasqTagConfig("tftest"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrSet("opnsense_dnsmasq_tag.test", "id"),
					resource.TestCheckResourceAttr("opnsense_dnsmasq_tag.test", "tag", "tftest"),
					resource.TestCheckResourceAttr("data.opnsense_dnsmasq_tag.test", "tag", "tftest"),
				),
			},
			{
				ResourceName:      "opnsense_dnsmasq_tag.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
			{
				Config: testAccDnsmasqTagConfig("tftest_updated"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("opnsense_dnsmasq_tag.test", "tag", "tftest_updated"),
				),
			},
		},
	})
}

func testAccDnsmasqTagConfig(tag string) string {
	return fmt.Sprintf(`
resource "opnsense_dnsmasq_tag" "test" {
  tag = %q
}

data "opnsense_dnsmasq_tag" "test" {
  id = opnsense_dnsmasq_tag.test.id
}
`, tag)
}
