package storage_test

import (
	"fmt"
	"testing"

	petname "github.com/dustinkirkland/golang-petname"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/terraform"

	"github.com/lxc/terraform-provider-incus/internal/acctest"
)

func TestAccStoragePool_dir(t *testing.T) {
	poolName := petname.Generate(2, "-")
	driverName := "dir"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool(poolName, driverName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "0"),
					// Ensure computed keys are not tracked.
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.source"),
				),
			},
			{
				// Ensure no error is thrown on update.
				Config: testAccStoragePool(poolName, driverName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "0"),
				),
			},
		},
	})
}

func TestAccStoragePool_zfs(t *testing.T) {
	poolName := petname.Generate(2, "-")
	driverName := "zfs"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool(poolName, driverName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "0"),
					// Ensure computed keys are not tracked.
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.zfs.pool_name"),
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.size"),
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.source"),
				),
			},
			{
				// Ensure no error is thrown on update.
				Config: testAccStoragePool(poolName, driverName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "0"),
				),
			},
		},
	})
}

func TestAccStoragePool_lvm(t *testing.T) {
	poolName := petname.Generate(2, "-")
	driverName := "lvm"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool(poolName, driverName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "0"),
					// Ensure computed keys are not tracked.
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.lvm.vg_name"),
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.lvm.thinpool_name"),
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.size"),
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.source"),
				),
			},
			{
				// Ensure no error is thrown on update.
				Config: testAccStoragePool(poolName, driverName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "0"),
				),
			},
		},
	})
}

func TestAccStoragePool_btrfs(t *testing.T) {
	poolName := petname.Generate(2, "-")
	driverName := "btrfs"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool(poolName, driverName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "0"),
					// Ensure computed keys are not tracked.
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.size"),
					resource.TestCheckNoResourceAttr("incus_storage_pool.storage_pool1", "config.source"),
				),
			},
			{
				// Ensure no error is thrown on update.
				Config: testAccStoragePool(poolName, driverName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "0"),
				),
			},
		},
	})
}

func TestAccStoragePool_config(t *testing.T) {
	poolName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool_config(poolName, "zfs"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", "zfs"),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "1"),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.size", "128MiB"),
				),
			},
			{
				Config: testAccStoragePool_config(poolName, "lvm"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", "lvm"),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "1"),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.size", "128MiB"),
				),
			},
			{
				Config: testAccStoragePool_config(poolName, "btrfs"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", "btrfs"),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.%", "1"),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "config.size", "128MiB"),
				),
			},
		},
	})
}

func TestAccStoragePool_project(t *testing.T) {
	poolName := petname.Generate(2, "-")
	projectName := petname.Name()
	driverName := "dir"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool_project(poolName, driverName, projectName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_project.project1", "name", projectName),
					resource.TestCheckResourceAttr("incus_project.project1", "config.%", "1"),
					resource.TestCheckResourceAttr("incus_project.project1", "config.features.storage.volumes", "false"),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "project", projectName),
				),
			},
		},
	})
}

func TestAccStoragePool_target(t *testing.T) {
	poolName := petname.Generate(2, "-")
	driverName := "dir"

	clusterMemberNames := make(map[string]struct{}, 10) // It is unlikely, that acceptance tests are executed against clusters > 10 nodes.

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckClustering(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool_target(poolName, driverName),

				Check: resource.ComposeTestCheckFunc(
					// This populates `clusterMemberNames` and therefore needs to be executed before the
					// check using this information.
					acctest.TestCheckGetClusterMemberNames(t, "data.incus_cluster.test", clusterMemberNames),

					// Since "count" is used to create the storage_pool1_per_node resources, each resource
					// is created the same, so it should be enough to just test one of them.
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1_per_node.0", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1_per_node.0", "description", ""), // Since target and description are mutual exclusive, we expect the default value in the state.
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1_per_node.0", "driver", driverName),
					resource.TestCheckResourceAttrSet("incus_storage_pool.storage_pool1_per_node.0", "target"),
					acctest.TestCheckResourceAttrInLookup("incus_storage_pool.storage_pool1_per_node.0", "target", clusterMemberNames),

					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "name", poolName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "driver", driverName),
					resource.TestCheckResourceAttr("incus_storage_pool.storage_pool1", "description", "clustered storage pool description"),
				),
			},
			{
				ResourceName:    "incus_storage_pool.storage_pool1_per_node[0]",
				ImportState:     true,
				ImportStateKind: resource.ImportBlockWithID,
				ImportStateIdFunc: func(s *terraform.State) (string, error) {
					pool, ok := s.RootModule().Resources["incus_storage_pool.storage_pool1_per_node.0"]
					if !ok {
						return "", fmt.Errorf("Storage pool %q not found in state", poolName)
					}

					return fmt.Sprintf("%s,target=%s", poolName, pool.Primary.Attributes["target"]), nil
				},
			},
		},
	})
}

func TestAccStoragePool_importBasic(t *testing.T) {
	poolName := petname.Generate(2, "-")
	driverName := "zfs"
	resourceName := "incus_storage_pool.storage_pool1"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool(poolName, driverName),
			},
			{
				ResourceName:                         resourceName,
				ImportStateId:                        poolName,
				ImportStateVerifyIdentifierAttribute: "name",
				ImportStateVerify:                    true,
				ImportState:                          true,
			},
		},
	})
}

func TestAccStoragePool_importConfig(t *testing.T) {
	poolName := petname.Generate(2, "-")
	driverName := "zfs"
	resourceName := "incus_storage_pool.storage_pool1"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool_config(poolName, driverName),
			},
			{
				ResourceName:                         resourceName,
				ImportStateId:                        poolName,
				ImportStateVerifyIdentifierAttribute: "name",
				ImportStateVerify:                    false, // State of "config" will be always empty.
				ImportState:                          true,
			},
		},
	})
}

func TestAccStoragePool_importProject(t *testing.T) {
	poolName := petname.Generate(2, "-")
	projectName := petname.Generate(2, "-")
	driverName := "zfs"
	resourceName := "incus_storage_pool.storage_pool1"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccStoragePool_project(poolName, driverName, projectName),
			},
			{
				ResourceName:                         resourceName,
				ImportStateId:                        fmt.Sprintf("%s/%s", projectName, poolName),
				ImportStateVerifyIdentifierAttribute: "name",
				ImportStateVerify:                    true,
				ImportState:                          true,
			},
		},
	})
}

func testAccStoragePool(name string, driver string) string {
	return fmt.Sprintf(`
resource "incus_storage_pool" "storage_pool1" {
  name        = "%s"
  driver      = "%s"
  description = "%[1]s"
}
	`, name, driver)
}

func testAccStoragePool_config(name string, driver string) string {
	return fmt.Sprintf(`
resource "incus_storage_pool" "storage_pool1" {
  name   = "%s"
  driver = "%s"
  config = {
    size = "128MiB"
  }
}
	`, name, driver)
}

func testAccStoragePool_project(name string, driver string, project string) string {
	return fmt.Sprintf(`
resource "incus_project" "project1" {
  name        = "%s"
  description = "Terraform provider test project"
  config = {
    "features.storage.volumes" = false
  }
}

resource "incus_storage_pool" "storage_pool1" {
  name    = "%s"
  driver  = "%s"
  project = incus_project.project1.name
}
	`, project, name, driver)
}

func testAccStoragePool_target(name, driver string) string {
	return fmt.Sprintf(`
data "incus_cluster" "test" {}

locals {
  member_names = [ for k, v in data.incus_cluster.test.members : k ]
}

resource "incus_storage_pool" "storage_pool1_per_node" {
  // Unfortunately, the terraform plugin test framework does not support
  // "for_each", so we need to use "count" as an alternative.
  count = length(local.member_names)

  name   = "%[1]s"
  driver = "%[2]s"
  target = local.member_names[count.index]
}

resource "incus_storage_pool" "storage_pool1" {
  depends_on = [
    incus_storage_pool.storage_pool1_per_node,
  ]

  name        = "%[1]s"
  driver      = "%[2]s"
  description = "clustered storage pool description"
}
`, name, driver)
}
