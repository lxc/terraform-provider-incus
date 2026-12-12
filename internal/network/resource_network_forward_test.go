package network_test

import (
	"fmt"
	"testing"

	petname "github.com/dustinkirkland/golang-petname"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"

	"github.com/lxc/terraform-provider-incus/internal/acctest"
)

func TestAccNetworkForward_basic(t *testing.T) {
	networkName := getNetworkName()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccNetworkForward(networkName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_network_forward.forward", "listen_address", "10.150.19.10"),
					resource.TestCheckResourceAttr("incus_network_forward.forward", "description", "Network Forward"),
					resource.TestCheckResourceAttr("incus_network_forward.forward", "config.target_address", "10.150.19.111"),
				),
			},
		},
	})
}

func TestAccNetworkForward_Ports(t *testing.T) {
	for _, tt := range []struct {
		name         string
		description1 string
		description2 string
		expected1    string
		expected2    string
	}{
		{name: "null", description1: "null", description2: "null"},
		{name: "empty", description1: `""`, description2: `""`},
		{name: "nonempty", description1: `"SSH"`, description2: `"HTTP"`, expected1: "SSH", expected2: "HTTP"},
		{name: "mixed", description1: "null", description2: `""`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			networkName := getNetworkName()

			entry1 := map[string]string{
				"description":    tt.expected1,
				"protocol":       "tcp",
				"listen_port":    "22",
				"target_port":    "2022",
				"target_address": "10.150.19.112",
			}

			entry2 := map[string]string{
				"description":    tt.expected2,
				"protocol":       "udp",
				"listen_port":    "80",
				"target_port":    "8080",
				"target_address": "10.150.19.112",
			}

			config := testAccNetworkForward_withPorts(networkName, tt.description1, tt.description2)

			resource.Test(t, resource.TestCase{
				PreCheck:                 func() { acctest.PreCheck(t) },
				ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config: config,
						Check: resource.ComposeTestCheckFunc(
							resource.TestCheckResourceAttr("incus_network_forward.forward", "listen_address", "10.150.19.10"),
							resource.TestCheckResourceAttr("incus_network_forward.forward", "description", "Network Forward"),
							resource.TestCheckResourceAttr("incus_network_forward.forward", "config.target_address", "10.150.19.111"),
							resource.TestCheckTypeSetElemNestedAttrs("incus_network_forward.forward", "ports.*", entry1),
							resource.TestCheckTypeSetElemNestedAttrs("incus_network_forward.forward", "ports.*", entry2),
						),
					},
					{Config: config, PlanOnly: true},
					{Config: config, PlanOnly: true},
				},
			})
		})
	}
}

func testAccNetworkForward(networkName string) string {
	return fmt.Sprintf(`
resource "incus_network" "forward" {
  name = "%s"

  config = {
    "ipv4.address" = "10.150.19.1/24"
    "ipv4.nat"     = "true"
    "ipv6.address" = "fd42:474b:622d:259d::1/64"
    "ipv6.nat"     = "true"
  }
}

resource "incus_network_forward" "forward" {
  network        = incus_network.forward.name
  description    = "Network Forward"
  listen_address = "10.150.19.10"

  config = {
	target_address = "10.150.19.111"
  }
}
`, networkName)
}

func testAccNetworkForward_withPorts(networkName string, description1 string, description2 string) string {
	return fmt.Sprintf(`
resource "incus_network" "forward" {
  name = "%s"

  config = {
    "ipv4.address" = "10.150.19.1/24"
    "ipv4.nat"     = "true"
    "ipv6.address" = "fd42:474b:622d:259d::1/64"
    "ipv6.nat"     = "true"
  }
}

resource "incus_network_forward" "forward" {
  network        = incus_network.forward.name
  description    = "Network Forward"
  listen_address = "10.150.19.10"

  config = {
	target_address = "10.150.19.111"
  }

  ports = [
    {
      description    = %[2]s
      protocol       = "tcp"
      listen_port    = "22"
      target_port    = "2022"
      target_address = "10.150.19.112"
    },
    {
      description    = %[3]s
      protocol       = "udp"
      listen_port    = "80"
      target_port    = "8080"
      target_address = "10.150.19.112"
    }
  ]
}
`, networkName, description1, description2)
}

func getNetworkName() string {
	maxLength := 15
	networkName := petname.Generate(2, "-")

	if len(networkName) > maxLength {
		return networkName[:maxLength]
	}

	return networkName
}
