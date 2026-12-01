package e2e_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
)

func nestedContainers(name string, block int, leafParent string) string {
	return providerBlock() + fmt.Sprintf(`
data "omniddi_ipam_node" "root" {
  protocol = "IPv4"
}

resource "omniddi_ipam_container" "top" {
  parent_id           = data.omniddi_ipam_node.root.id
  name                = "%[1]s-top"
  cidr                = "198.18.%[2]d.0/23"
  deletion_protection = false
}

resource "omniddi_ipam_container" "mid" {
  parent_id           = omniddi_ipam_container.top.id
  name                = "%[1]s-mid"
  cidr                = "198.18.%[2]d.0/24"
  deletion_protection = false
}

resource "omniddi_ipam_container" "leaf" {
  parent_id           = %[3]s
  name                = "%[1]s-leaf"
  cidr                = "198.18.%[2]d.0/25"
  deletion_protection = false
  depends_on          = [omniddi_ipam_container.mid]
}
`, name, block, leafParent)
}

func TestAccIPAM_ContainerNeedsImmediateParent(t *testing.T) {
	name, block := uniqueName(), octet()&^1
	var leafID string

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { preCheck(t) },
		ProtoV6ProviderFactories: factories,
		Steps: []resource.TestStep{
			{
				Config:      nestedContainers(name, block, "omniddi_ipam_container.top.id"),
				ExpectError: regexp.MustCompile(`parent_id is not the immediate parent`),
			},
			{
				Config:           nestedContainers(name, block, "omniddi_ipam_container.mid.id"),
				ConfigPlanChecks: emptyPlanAfterApply(),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttrPair("omniddi_ipam_container.leaf", "parent_id", "omniddi_ipam_container.mid", "id"),
					func(s *terraform.State) error {
						leafID = s.RootModule().Resources["omniddi_ipam_container.leaf"].Primary.ID
						return nil
					},
				),
			},
			{
				Config:      nestedContainers(name, block, "omniddi_ipam_container.top.id"),
				ExpectError: regexp.MustCompile(`(?s)parent_id is not the immediate parent.*Nothing\s+was\s+changed`),
			},
			{
				Config:           nestedContainers(name, block, "omniddi_ipam_container.mid.id"),
				ConfigPlanChecks: resource.ConfigPlanChecks{PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()}},
				Check: func(s *terraform.State) error {
					if got := s.RootModule().Resources["omniddi_ipam_container.leaf"].Primary.ID; got != leafID {
						return fmt.Errorf("leaf container id changed from %s to %s; the rejected parent change must not destroy it", leafID, got)
					}
					return nil
				},
			},
		},
	})
}
