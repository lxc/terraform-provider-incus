package instance_test

import (
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"path/filepath"
	"regexp"
	"testing"

	petname "github.com/dustinkirkland/golang-petname"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"

	"github.com/lxc/terraform-provider-incus/internal/acctest"
)

func TestAccInstance_basic(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_basic(instanceName, acctest.TestImage),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "ephemeral", "false"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "image", acctest.TestImage),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
				),
			},
		},
	})
}

func TestAccInstance_timeouts(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_timeouts(instanceName, acctest.TestImage),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "timeouts.create", "10m"),
				),
			},
		},
	})
}

func TestAccInstance_noImage(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_noImage(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "ephemeral", "false"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
				),
			},
		},
	})
}

func TestAccInstance_noImageWithArchitecture(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	architecture := "x86_64"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckX86_64(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_noImageWithArchitecture(instanceName, architecture),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "architecture", architecture),
				),
			},
		},
	})
}

func TestAccInstance_ephemeral(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_ephemeral(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "ephemeral", "true"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
				),
			},
		},
	})
}

func TestAccInstance_ephemeralStopped(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccInstance_ephemeralStopped(instanceName),
				ExpectError: regexp.MustCompile(fmt.Sprintf("Instance %q is ephemeral and cannot be stopped", instanceName)),
			},
		},
	})
}

func TestAccInstance_execTriggerOnChangeRunsOnCreate(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_execOnChangeCreateFile(instanceName, "v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v1"),
				),
			},
			{
				// The file is created on the first apply; this step verifies it exists.
				Config: testAccInstance_execOnChangeVerifyFile(instanceName, "v2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v2"),
				),
			},
		},
	})
}

func TestAccInstance_execTriggerOnChangeSkipsOnUnchangedUpdate(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_execOnChangeGuard(instanceName, "v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v1"),
				),
			},
			{
				// The guard command would fail if the exec re-ran without changes.
				Config: testAccInstance_execOnChangeGuard(instanceName, "v2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v2"),
				),
			},
		},
	})
}

func TestAccInstance_execTriggerOnChangeRunsOnChangedUpdate(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_execOnChangeSuccess(instanceName, "v1"),
			},
			{
				// This step fails only if the exec runs after the change.
				Config:      testAccInstance_execOnChangeFail(instanceName, "v2"),
				ExpectError: regexp.MustCompile("Failed to execute command"),
			},
		},
	})
}

func TestAccInstance_execTriggerOnceRunsOnlyOnCreate(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_execOnceCreateFile(instanceName, "v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v1"),
				),
			},
			{
				// The verify command proves the file was created on the first apply.
				Config: testAccInstance_execOnceVerifyAndGuard(instanceName, "v2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v2"),
				),
			},
		},
	})
}

func TestAccInstance_execWorkingDir(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_execWorkingDirWrite(instanceName, "v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v1"),
				),
			},
			{
				Config: testAccInstance_execWorkingDirVerify(instanceName, "v2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v2"),
				),
			},
		},
	})
}

func TestAccInstance_execEnvironment(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_execEnvironmentWrite(instanceName, "v1"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v1"),
				),
			},
			{
				Config: testAccInstance_execEnvironmentVerify(instanceName, "v2"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "description", "v2"),
				),
			},
		},
	})
}

func TestAccInstance_execTimeout(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccInstance_execTimeout(instanceName),
				ExpectError: regexp.MustCompile("context deadline exceeded"),
			},
		},
	})
}

func TestAccInstance_waitForFailureKeepsStateInProject(t *testing.T) {
	projectName := petname.Generate(2, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccInstance_waitForDelayInProject(projectName, instanceName, "not-a-duration"),
				ExpectError: regexp.MustCompile("Failed to wait for instance"),
			},
			{
				Config: testAccInstance_waitForDelayInProject(projectName, instanceName, "1s"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_project.project1", "name", projectName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "project", projectName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.type", "delay"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.delay", "1s"),
				),
			},
		},
	})
}

func TestAccInstance_container(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_container(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "container"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "false"),
				),
			},
		},
	})
}

func TestAccInstance_virtualMachine(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckVirtualization(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_virtualMachine(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "virtual-machine"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
				),
			},
		},
	})
}

func TestAccInstance_virtualMachineAddTpmWhileStopped(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckVirtualization(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_started(instanceName, "virtual-machine"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "virtual-machine"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
				),
			},
			{
				Config: testAccInstance_stopped(instanceName, "virtual-machine"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "false"),
				),
			},
			{
				Config: testAccInstance_virtualMachineWithTpm(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "true"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.name", "tpm"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "tpm"),
				),
			},
		},
	})
}

func TestAccInstance_virtualMachineNoDevIncus(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckVirtualization(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_virtualMachineNoDevIncus(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "virtual-machine"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.security.guestapi", "false"),
				),
			},
		},
	})
}

func TestAccInstance_restartContainer(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	instanceType := "container"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_started(instanceName, instanceType),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", instanceType),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "true"),
					resource.TestCheckResourceAttrSet("incus_instance.instance1", "mac_address"),
					resource.TestCheckResourceAttrSet("incus_instance.instance1", "ipv4_address"),
					resource.TestCheckResourceAttrSet("incus_instance.instance1", "ipv6_address"),
				),
			},
			{
				Config: testAccInstance_stopped(instanceName, instanceType),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "false"),
				),
			},
			{
				// Verifies that instance is started with network.
				Config: testAccInstance_started(instanceName, instanceType),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "true"),
				),
			},
		},
	})
}

func TestAccInstance_restartVirtualMachine(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	instanceType := "virtual-machine"

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckVirtualization(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_started(instanceName, instanceType),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", instanceType),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "true"),
					resource.TestCheckResourceAttrSet("incus_instance.instance1", "mac_address"),
					resource.TestCheckResourceAttrSet("incus_instance.instance1", "ipv4_address"),
					resource.TestCheckResourceAttrSet("incus_instance.instance1", "ipv6_address"),
				),
			},
			{
				Config: testAccInstance_stopped(instanceName, instanceType),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "false"),
				),
			},
			{
				Config: testAccInstance_started(instanceName, instanceType),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "true"),
				),
			},
		},
	})
}

func TestAccInstance_remoteImage(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_remoteImage(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "image", acctest.TestImage),
				),
			},
		},
	})
}

func TestAccInstance_config(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_config(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.boot.autostart", "1"),
				),
			},
		},
	})
}

func TestAccInstance_updateConfig(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_updateConfig1(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.boot.autostart", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.user.dummy", "5"),
				),
			},
			{
				Config: testAccInstance_updateConfig2(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.user.dummy", "5"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.user.user-data", "#cloud-config"),
					resource.TestCheckNoResourceAttr("incus_instance.instance1", "config.boot.autostart"),
				),
			},
			{
				Config: testAccInstance_updateConfig3(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.user.dummy", "5"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.user.user-data", "#cloud-config"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.cloud-init.vendor-data", "#cloud-config"),
				),
			},
		},
	})
}

func TestAccInstance_addProfile(t *testing.T) {
	profileName := petname.Generate(2, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_addProfile_1(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
				),
			},
			{
				Config: testAccInstance_addProfile_2(profileName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_profile.profile1", "name", profileName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "2"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.1", profileName),
				),
			},
		},
	})
}

func TestAccInstance_removeProfile(t *testing.T) {
	profileName := petname.Generate(2, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_removeProfile_1(profileName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_profile.profile1", "name", profileName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "2"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.1", profileName),
				),
			},
			{
				Config: testAccInstance_removeProfile_2(profileName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_profile.profile1", "name", profileName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
				),
			},
		},
	})
}

func TestAccInstance_noProfile(t *testing.T) {
	name := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_noProfile(name),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_storage_pool.pool1", "name", name),
					resource.TestCheckResourceAttr("incus_storage_pool.pool1", "driver", "zfs"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", name),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "0"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "disk"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.pool", name),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.path", "/"),
				),
			},
		},
	})
}

func TestAccInstance_device(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_device_1(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.name", "shared"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "disk"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.source", "/tmp"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.path", "/tmp/shared"),
				),
			},
			{
				Config: testAccInstance_device_2(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.name", "shared"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "disk"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.source", "/tmp"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.path", "/tmp/shared2"),
				),
			},
		},
	})
}

func TestAccInstance_devicePropertiesNull(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_devicePropertiesNull(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.name", "shared"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "disk"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.source", "/tmp"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.path", "/tmp/shared"),
				),
			},
			{
				Config:             testAccInstance_devicePropertiesNull(instanceName),
				PlanOnly:           true,
				ExpectNonEmptyPlan: false,
			},
		},
	})
}

func TestAccInstance_addDevice(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_addDevice_1(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "0"),
				),
			},
			{
				Config: testAccInstance_addDevice_2(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.name", "shared"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "disk"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.source", "/tmp"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.path", "/tmp/shared"),
				),
			},
		},
	})
}

func TestAccInstance_removeDevice(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_removeDevice_1(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.name", "shared"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "disk"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.source", "/tmp"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.path", "/tmp/shared"),
				),
			},
			{
				Config: testAccInstance_removeDevice_2(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "0"),
				),
			},
		},
	})
}

func TestAccInstance_fileUploadContent(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_fileUploadContent_1(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.mode", "0644"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.content", "Hello, World!\n"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.target_path", "/foo/bar.txt"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.create_directories", "true"),
				),
			},
			{
				Config: testAccInstance_fileUploadContent_2(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.mode", "0777"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.content", "Hello, World!\n"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.target_path", "/foo/bar.txt"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.create_directories", "true"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.directory_mode", "0777"),
				),
			},
			{
				Config: testAccInstance_fileUploadContent_3(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.mode", "0777"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.content", "Goodbye, World!\n"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.target_path", "/foo/bar.txt"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.create_directories", "false"),
				),
			},
		},
	})
}

func TestAccInstance_fileUploadContentBase64(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	// Neither value is valid UTF-8.
	content1 := []byte{0x1f, 0x8b, 0x00, 0xff, 0x0a}
	content2 := []byte{0x1f, 0x8b, 0x00, 0xfe, 0x0a}

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config:      testAccInstance_fileUploadContentBase64(instanceName, `content_base64 = "not base64"`, nil),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("Invalid base64 value"),
			},
			{
				Config:      testAccInstance_fileUploadContentBase64(instanceName, "content_base64 = \"SGVsbG8=\"\ncontent = \"Hello\"", nil),
				PlanOnly:    true,
				ExpectError: regexp.MustCompile("Invalid Attribute Combination"),
			},
			{
				Config: testAccInstance_fileUploadContentBase64(instanceName, fmt.Sprintf("content_base64 = %q", base64.StdEncoding.EncodeToString(content1)), content1),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.content_base64", base64.StdEncoding.EncodeToString(content1)),
					resource.TestCheckNoResourceAttr("incus_instance.instance1", "file.0.content"),
				),
			},
			{
				Config: testAccInstance_fileUploadContentBase64(instanceName, fmt.Sprintf("content_base64 = %q", base64.StdEncoding.EncodeToString(content2)), content2),
				Check:  resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.content_base64", base64.StdEncoding.EncodeToString(content2)),
			},
			{
				Config: testAccInstance_fileUploadContentBase64(instanceName, `content = "Hello"`, []byte("Hello")),
				Check:  resource.TestCheckNoResourceAttr("incus_instance.instance1", "file.0.content_base64"),
			},
		},
	})
}

func TestAccInstance_fileUploadContent_VM(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckVirtualization(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_fileUploadContent_VM(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "virtual-machine"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.mode", "0777"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.content", "Hello from VM!\n"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.target_path", "/foo/bar.txt"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.create_directories", "true"),
				),
			},
		},
	})
}

func TestAccInstance_fileUploadSource(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_fileUploadSource(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.mode", "0644"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.source_path", "../acctest/fixtures/test-file.txt"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.target_path", "/foo/bar.txt"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.create_directories", "true"),
				),
			},
		},
	})
}

func TestAccInstance_configLimits(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_configLimits_1(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.%", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.limits.cpu", "1"),
				),
			},
			{
				Config: testAccInstance_configLimits_2(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.%", "2"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.limits.cpu", "2"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.limits.memory", "128MiB"),
				),
			},
		},
	})
}

func TestAccInstance_accessInterface(t *testing.T) {
	networkName1 := petname.Generate(1, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_accessInterface(networkName1, instanceName),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"incus_instance.instance1",
						tfjsonpath.New("interfaces").AtMapKey("eth0").AtMapKey("name"),
						knownvalue.StringExact("eth0"),
					),
					statecheck.ExpectKnownValue(
						"incus_instance.instance1",
						tfjsonpath.New("interfaces").AtMapKey("eth0").AtMapKey("type"),
						knownvalue.StringExact("broadcast"),
					),
					statecheck.ExpectKnownValue(
						"incus_instance.instance1",
						tfjsonpath.New("interfaces").AtMapKey("eth0").AtMapKey("state"),
						knownvalue.StringExact("up"),
					),
					statecheck.ExpectKnownValue(
						"incus_instance.instance1",
						tfjsonpath.New("interfaces").AtMapKey("eth0").AtMapKey("ip_addresses").AtSliceIndex(0).AtMapKey("address"),
						knownvalue.StringExact("10.150.19.200"),
					),
					statecheck.ExpectKnownValue(
						"incus_instance.instance1",
						tfjsonpath.New("interfaces").AtMapKey("eth0").AtMapKey("ip_addresses").AtSliceIndex(0).AtMapKey("family"),
						knownvalue.StringExact("inet"),
					),
					statecheck.ExpectKnownValue(
						"incus_instance.instance1",
						tfjsonpath.New("interfaces").AtMapKey("eth0").AtMapKey("ip_addresses").AtSliceIndex(0).AtMapKey("scope"),
						knownvalue.StringExact("global"),
					),
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_network.network1", "name", networkName1),
					resource.TestCheckResourceAttr("incus_network.network1", "config.ipv4.address", "10.150.19.1/24"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.%", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.user.access_interface", "eth0"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.name", "eth0"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "nic"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.nictype", "bridged"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.parent", networkName1),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.ipv4.address", "10.150.19.200"),
					resource.TestCheckResourceAttrSet("incus_instance.instance1", "mac_address"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "ipv4_address", "10.150.19.200"),
					resource.TestCheckResourceAttrSet("incus_instance.instance1", "ipv6_address"),
				),
			},
		},
	})
}

func TestAccInstance_target(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	clusterMemberNames := make(map[string]struct{}, 10) // It is unlikely, that acceptance tests are executed against clusters > 10 nodes.

	var target1, target2 string

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckClustering(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_target(instanceName),
				Check: resource.ComposeTestCheckFunc(
					// This populates `clusterMemberNames` and therefore needs to be executed before the
					// check using this information.
					acctest.TestCheckGetClusterMemberNames(t, "data.incus_cluster.test", clusterMemberNames),

					resource.TestCheckResourceAttr("incus_instance.instance1", "name", fmt.Sprintf("%s-1", instanceName)),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "image", acctest.TestImage),
					acctest.TestCheckResourceAttrInLookup("incus_instance.instance1", "target", clusterMemberNames),
					resource.TestCheckResourceAttrWith("incus_instance.instance1", "target", func(value string) error {
						target1 = value
						return nil
					}),

					resource.TestCheckResourceAttr("incus_instance.instance2", "name", fmt.Sprintf("%s-2", instanceName)),
					resource.TestCheckResourceAttr("incus_instance.instance2", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance2", "image", acctest.TestImage),
					acctest.TestCheckResourceAttrInLookup("incus_instance.instance2", "target", clusterMemberNames),
					resource.TestCheckResourceAttrWith("incus_instance.instance2", "target", func(value string) error {
						target2 = value
						return nil
					}),
				),
			},
			{
				// Swapping the targets moves the instances in-place rather than replacing them.
				SkipFunc: func() (bool, error) {
					return len(clusterMemberNames) < 2, nil
				},
				Config: testAccInstance_targetSwapped(instanceName),
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{
						plancheck.ExpectResourceAction("incus_instance.instance1", plancheck.ResourceActionUpdate),
						plancheck.ExpectResourceAction("incus_instance.instance2", plancheck.ResourceActionUpdate),
					},
				},
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttrPtr("incus_instance.instance1", "target", &target2),

					resource.TestCheckResourceAttr("incus_instance.instance2", "status", "Running"),
					resource.TestCheckResourceAttrPtr("incus_instance.instance2", "target", &target1),
				),
			},
		},
	})
}

func TestAccInstance_createProject(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	projectName := petname.Name()

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_project(projectName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_project.project1", "name", projectName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "project", projectName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
				),
			},
		},
	})
}

func TestAccInstance_removeProject(t *testing.T) {
	projectName := petname.Generate(2, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_removeProject_1(projectName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_project.project1", "name", projectName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "project", projectName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
				),
			},
			{
				Config: testAccInstance_removeProject_2(projectName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_project.project1", "name", projectName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckNoResourceAttr("incus_instance.instance1", "project"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
				),
			},
		},
	})
}

func TestAccInstance_importBasic(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	resourceName := "incus_instance.instance1"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_basic(instanceName, acctest.TestImage),
			},
			{
				ResourceName:                         resourceName,
				ImportStateId:                        fmt.Sprintf("%s,image=%s", instanceName, acctest.TestImage),
				ImportStateVerifyIdentifierAttribute: "name",
				ImportStateVerify:                    true,
				ImportStateVerifyIgnore: []string{
					"interfaces",
					"ipv4_address",
					"ipv6_address",
				},
				ImportState: true,
			},
		},
	})
}

func TestAccInstance_importProject(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	projectName := petname.Generate(2, "-")
	resourceName := "incus_instance.instance1"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_project(projectName, instanceName),
			},
			{
				ResourceName:                         resourceName,
				ImportStateId:                        fmt.Sprintf("%s/%s,image=%s", projectName, instanceName, acctest.TestImage),
				ImportStateVerifyIdentifierAttribute: "name",
				ImportStateVerify:                    true,
				ImportStateVerifyIgnore: []string{
					"interfaces",
					"ipv4_address",
					"ipv6_address",
				},
				ImportState: true,
			},
		},
	})
}

func TestAccInstance_oci(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	ociImage := "docker:alpine:latest"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_basic(instanceName, ociImage),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "ephemeral", "false"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "image", ociImage),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
				),
			},
		},
	})
}

func TestAccInstance_ociWithRemote(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	ociImage := "docker:alpine:latest"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_ociWithRemote(instanceName, ociImage),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "ephemeral", "false"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "image", ociImage),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "profiles.0", "default"),
				),
			},
		},
	})
}

func TestAccInstance_sourceInstance(t *testing.T) {
	projectName := petname.Name()
	sourceInstanceName := petname.Generate(2, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_sourceInstance(projectName, sourceInstanceName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance2", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance2", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance2", "ephemeral", "false"),
					resource.TestCheckResourceAttr("incus_instance.instance2", "source_instance.name", sourceInstanceName),
					resource.TestCheckResourceAttr("incus_instance.instance2", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance2", "profiles.0", "default"),
					resource.TestCheckResourceAttr("incus_instance.instance2", "config.limits.memory", "512MiB"),
				),
			},
		},
	})
}

func TestAccInstance_sourceInstanceWithSnapshot(t *testing.T) {
	projectName := petname.Name()
	sourceInstanceName := petname.Generate(2, "-")
	snapshotName := "snap0"
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_sourceInstanceWithSnapshot(projectName, sourceInstanceName, snapshotName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance2", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance2", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance2", "ephemeral", "false"),
					resource.TestCheckResourceAttr("incus_instance.instance2", "source_instance.name", sourceInstanceName),
					resource.TestCheckResourceAttr("incus_instance.instance2", "source_instance.snapshot", snapshotName),
					resource.TestCheckResourceAttr("incus_instance.instance2", "profiles.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance2", "profiles.0", "default"),
				),
			},
		},
	})
}

func TestAccInstance_sourceFile(t *testing.T) {
	tmpDir := t.TempDir()
	backupFile := filepath.Join(tmpDir, "backup.tar.gz")

	sourceInstanceName := petname.Generate(2, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"null": {
				Source:            "null",
				VersionConstraint: ">= 3.0.0",
			},
		},
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_sourceFileExportInstance(sourceInstanceName, backupFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", sourceInstanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "image", acctest.TestImage),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
				),
			},
			{
				Config: `#`, // Empty config to remove instance. Comment is required, since empty string is seen as zero value.
			},
			{
				Config: testAccInstance_sourceFile(instanceName, backupFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "source_file", backupFile),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "config.limits.memory", "512MiB"),
				),
			},
		},
	})
}

func TestAccInstance_sourceFileWithStorage(t *testing.T) {
	tmpDir := t.TempDir()
	backupFile := filepath.Join(tmpDir, "backup.tar.gz")

	sourceInstanceName := petname.Generate(2, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"null": {
				Source:            "null",
				VersionConstraint: ">= 3.0.0",
			},
		},
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_sourceFileExportInstance(sourceInstanceName, backupFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", sourceInstanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "image", acctest.TestImage),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
				),
			},
			{
				Config: `#`, // Empty config to remove instance. Comment is required, since empty string is seen as zero value.
			},
			{
				Config: testAccInstance_sourceFileWithStorage(instanceName, backupFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "source_file", backupFile),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.name", "storage"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.type", "disk"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.path", "/"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "device.0.properties.pool", "default"),
				),
			},
		},
	})
}

func TestAccInstance_sourceFile_fileUploadContent(t *testing.T) {
	tmpDir := t.TempDir()
	backupFile := filepath.Join(tmpDir, "backup.tar.gz")

	sourceInstanceName := petname.Generate(2, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		ExternalProviders: map[string]resource.ExternalProvider{
			"null": {
				Source:            "null",
				VersionConstraint: ">= 3.0.0",
			},
		},
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_sourceFileExportInstance(sourceInstanceName, backupFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", sourceInstanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "image", acctest.TestImage),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
				),
			},
			{
				Config: `#`, // Empty config to remove instance. Comment is required, since empty string is seen as zero value.
			},
			{
				Config: testAccInstance_sourceFile_fileUploadContent(instanceName, backupFile),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "source_file", backupFile),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.#", "1"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.mode", "0644"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.content", "Hello, World!\n"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.target_path", "/foo/bar.txt"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "file.0.create_directories", "true"),
				),
			},
		},
	})
}

func TestAccInstance_waitForAgent(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckVirtualization(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_waitForAgent(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "virtual-machine"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.type", "agent"),
				),
			},
		},
	})
}

func TestAccInstance_waitForDelay(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	delay := "3s"

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_waitForDelay(instanceName, delay),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.type", "delay"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.delay", delay),
				),
			},
		},
	})
}

func TestAccInstance_waitForCloudInitContainer(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_waitForCloudInit(instanceName, "container"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.type", "cloud-init"),
				),
			},
		},
	})
}

func TestAccInstance_waitForCloudInitVM(t *testing.T) {
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckVirtualization(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_waitForCloudInit(instanceName, "virtual-machine"),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "virtual-machine"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.type", "cloud-init"),
				),
			},
		},
	})
}

func TestAccInstance_waitForIPv4(t *testing.T) {
	networkName := petname.Generate(1, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_waitForIPv4(networkName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.type", "ipv4"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.nic", "eth0"),
				),
			},
		},
	})
}

func TestAccInstance_waitForIPv6(t *testing.T) {
	networkName := petname.Generate(1, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_waitForIPv6(networkName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.type", "ipv6"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.nic", "eth0"),
				),
			},
		},
	})
}

func TestAccInstance_waitForIPv4AndIPv6(t *testing.T) {
	networkName := petname.Generate(1, "-")
	instanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccInstance_waitForIPv4AndIPv6(networkName, instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.type", "ipv4"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.0.nic", "eth0"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.1.type", "ipv6"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "wait_for.1.nic", "eth0"),
				),
			},
		},
	})
}

func TestAccInstance_containerRename(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	newInstanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { acctest.PreCheck(t) },
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Test rename by changing the name attribute while keeping the same resource identifier.
				// This verifies that the instance is renamed in-place rather than destroyed and recreated.
				// The resource name "instance1" remains constant across both steps.
				Config: testAccInstance_container(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "container"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "false"),
				),
			},
			{
				Config: testAccInstance_container(newInstanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", newInstanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "container"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Stopped"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "running", "false"),
				),
			},
		},
	})
}

func TestAccInstance_virtualMachineRename(t *testing.T) {
	instanceName := petname.Generate(2, "-")
	newInstanceName := petname.Generate(2, "-")

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			acctest.PreCheck(t)
			acctest.PreCheckVirtualization(t)
		},
		ProtoV6ProviderFactories: acctest.ProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				// Test rename by changing the name attribute while keeping the same resource identifier.
				// This verifies that the instance is renamed in-place rather than destroyed and recreated.
				// The resource name "instance1" remains constant across both steps.
				Config: testAccInstance_virtualMachine(instanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", instanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "virtual-machine"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
				),
			},
			{
				Config: testAccInstance_virtualMachine(newInstanceName),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttr("incus_instance.instance1", "name", newInstanceName),
					resource.TestCheckResourceAttr("incus_instance.instance1", "type", "virtual-machine"),
					resource.TestCheckResourceAttr("incus_instance.instance1", "status", "Running"),
				),
			},
		},
	})
}

func testAccInstance_basic(name string, image string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
}
	`, name, image)
}

func testAccInstance_timeouts(name string, image string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  timeouts {
    create = "10m"
  }
}
	`, name, image)
}

func testAccInstance_ociWithRemote(name string, image string) string {
	return fmt.Sprintf(`
provider "incus" {
  remote {
    name     = "docker"
    address  = "https://docker.io"
    protocol = "oci"
    public   = true
  }
}

resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
}
	`, name, image)
}

func testAccInstance_noImage(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  running = false
}
	`, name)
}

func testAccInstance_noImageWithArchitecture(name string, architecture string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name         = "%s"
  architecture = "%s"
  running      = false
}
	`, name, architecture)
}

func testAccInstance_ephemeral(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name      = "%s"
  image     = "%s"
  profiles  = ["default"]
  ephemeral = true
}
	`, name, acctest.TestImage)
}

func testAccInstance_ephemeralStopped(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name      = "%s"
  image     = "%s"
  running   = false
  ephemeral = true
}`, name, acctest.TestImage)
}

func testAccInstance_container(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name    = "%s"
  image   = "%s"
  type    = "container"
  running = false
}
	`, name, acctest.TestImage)
}

func testAccInstance_virtualMachine(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  type  = "virtual-machine"

  config = {
    # Alpine images do not support secureboot.
    "security.secureboot" = false
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_virtualMachineWithTpm(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  type  = "virtual-machine"

  config = {
    # Alpine images do not support secureboot.
    "security.secureboot" = false
  }

  device {
    name       = "tpm"
    type       = "tpm"
    properties = {}
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_virtualMachineNoDevIncus(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  type  = "virtual-machine"

  config = {
    # Alpine images do not support secureboot.
    "security.secureboot" = false
    "security.guestapi"   = false
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_started(name string, instanceType string) string {
	var config string
	if instanceType == "virtual-machine" {
		config = `"security.secureboot" = false`
	}

	waitForNetworkConfig := `
  wait_for {
    type = "ipv4"
    nic  = "eth0"
  }

  wait_for {
    type = "ipv6"
    nic  = "eth0"
  }
`

	var waitForAgentConfig string
	if instanceType == "virtual-machine" {
		waitForAgentConfig = `wait_for { type = "agent" }`
	}

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name    = "%s"
  image   = "%s"
  type    = "%s"
  running = true

  config = {
    %s
  }

	%s
  %s
}
	`, name, acctest.TestImage, instanceType, config, waitForNetworkConfig, waitForAgentConfig)
}

func testAccInstance_stopped(name string, instanceType string) string {
	var config string
	if instanceType == "virtual-machine" {
		config = `"security.secureboot" = false`
	}

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name    = "%s"
  image   = "%s"
  type    = "%s"
  running = false

  config = {
    %s
  }
}
	`, name, acctest.TestImage, instanceType, config)
}

func testAccInstance_config(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  config = {
    "boot.autostart" = 1
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_updateConfig1(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  config = {
    "user.dummy"     = 5
    "boot.autostart" = 1
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_updateConfig2(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  config = {
    "user.dummy"     = 5
    "user.user-data" = "#cloud-config"
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_updateConfig3(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  config = {
    "user.dummy"             = 5
    "user.user-data"         = "#cloud-config"
    "cloud-init.vendor-data" = "#cloud-config"
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_addProfile_1(instanceName string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
}
	`, instanceName, acctest.TestImage)
}

func testAccInstance_addProfile_2(profileName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_profile" "profile1" {
  name = "%s"
}

resource "incus_instance" "instance1" {
  name     = "%s"
  image    = "%s"
  profiles = ["default", incus_profile.profile1.name]
}
	`, profileName, instanceName, acctest.TestImage)
}

func testAccInstance_removeProfile_1(profileName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_profile" "profile1" {
  name = "%s"
}

resource "incus_instance" "instance1" {
  name     = "%s"
  image    = "%s"
  profiles = ["default", incus_profile.profile1.name]
}
	`, profileName, instanceName, acctest.TestImage)
}

func testAccInstance_removeProfile_2(profileName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_profile" "profile1" {
  name = "%s"
}

resource "incus_instance" "instance1" {
  name     = "%s"
  image    = "%s"
  profiles = ["default"]
}
	`, profileName, instanceName, acctest.TestImage)
}

func testAccInstance_noProfile(name string) string {
	return fmt.Sprintf(`
resource "incus_storage_pool" "pool1" {
  name   = "%[1]s"
  driver = "zfs"
}

resource "incus_instance" "instance1" {
  name             = "%[1]s"
  image            = "%s"
  profiles         = []

  device {
    name = "root"
    type = "disk"
    properties = {
	path = "/"
	pool = incus_storage_pool.pool1.name
    }
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_device_1(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  device {
    name = "shared"
    type = "disk"
    properties = {
      source = "/tmp"
      path   = "/tmp/shared"
    }
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_device_2(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  device {
    name = "shared"
    type = "disk"
    properties = {
      source = "/tmp"
      path   = "/tmp/shared2"
    }
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_devicePropertiesNull(name string) string {
	return fmt.Sprintf(`
variable "readonly" {
  type    = string
  default = null
}

resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  device {
    name = "shared"
    type = "disk"
    properties = {
      source   = "/tmp"
      path     = "/tmp/shared"
      readonly = var.readonly
    }
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_addDevice_1(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
}
	`, name, acctest.TestImage)
}

func testAccInstance_addDevice_2(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  device {
    name = "shared"
    type = "disk"
    properties = {
      source = "/tmp"
      path   = "/tmp/shared"
    }
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_removeDevice_1(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  device {
    name = "shared"
    type = "disk"
    properties = {
      source = "/tmp"
      path   = "/tmp/shared"
    }
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_removeDevice_2(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
}
	`, name, acctest.TestImage)
}

func testAccInstance_fileUploadContent_1(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  file {
    content            = "Hello, World!\n"
    target_path        = "/foo/bar.txt"
    mode               = "0644"
    create_directories = true
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_fileUploadContent_2(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  file {
    content            = "Hello, World!\n"
    target_path        = "/foo/bar.txt"
    mode               = "0777"
    create_directories = true
    directory_mode     = "0777"
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_fileUploadContent_3(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  file {
    content            = "Goodbye, World!\n"
    target_path        = "/foo/bar.txt"
    mode               = "0777"
    create_directories = false
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_fileUploadContentBase64(name string, content string, expected []byte) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  file {
    %s
    target_path        = "/foo/bar.bin"
    mode               = "0644"
    create_directories = true
  }

  # Fails the apply if the uploaded bytes differ.
  exec = {
    "verify" = {
      command = ["sh", "-c", "echo '%x  /foo/bar.bin' | sha256sum -c"]
    }
  }
}
	`, name, acctest.TestImage, content, sha256.Sum256(expected))
}

func testAccInstance_fileUploadContent_VM(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  type  = "virtual-machine"

  config = {
    # Alpine images do not support secureboot.
    "security.secureboot" = false
  }

	wait_for {
		type = "agent"
	}

  file {
    content            = "Hello from VM!\n"
    target_path        = "/foo/bar.txt"
    mode               = "0777"
    create_directories = true
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_fileUploadSource(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  file {
    source_path        = "../acctest/fixtures/test-file.txt"
    target_path        = "/foo/bar.txt"
    mode               = "0644"
    create_directories = true
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_remoteImage(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
}
	`, name, acctest.TestImage)
}

func testAccInstance_configLimits_1(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  config = {
    "limits.cpu" = 1
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_configLimits_2(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  config = {
    "limits.cpu"    = 2
    "limits.memory" = "128MiB"
  }
}
	`, name, acctest.TestImage)
}

func testAccInstance_accessInterface(networkName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_network" "network1" {
  name = "%s"

  config = {
    "ipv4.address" = "10.150.19.1/24"
  }
}

resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  config = {
    "user.access_interface" = "eth0"
  }

  wait_for {
    type = "ipv4"
    nic = "eth0"
  }

  device {
    name = "eth0"
    type = "nic"

    properties = {
      nictype        = "bridged"
      parent         = "${incus_network.network1.name}"
      "ipv4.address" = "10.150.19.200"
    }
  }
}
	`, networkName, instanceName, acctest.TestImage)
}

func testAccInstance_target(name string) string {
	return fmt.Sprintf(`
data "incus_cluster" "test" {}

locals {
  member_names = [ for k, v in data.incus_cluster.test.members : k ]
}

resource "incus_instance" "instance1" {
  name   = "%[1]s-1"
  image  = "%[2]s"
  target = local.member_names[0] // first cluster member
}

resource "incus_instance" "instance2" {
  name   = "%[1]s-2"
  image  = "%[2]s"
  // Using "length(local.member_names) - 1" instead of "-1", since negative indices
  // are broken in tofu 1.10.5: https://github.com/hashicorp/terraform/issues/36369
  target = element(tolist(local.member_names), length(local.member_names) - 1) // last cluster member
}
	`, name, acctest.TestImage)
}

func testAccInstance_targetSwapped(name string) string {
	return fmt.Sprintf(`
data "incus_cluster" "test" {}

locals {
  member_names = [ for k, v in data.incus_cluster.test.members : k ]
}

resource "incus_instance" "instance1" {
  name   = "%[1]s-1"
  image  = "%[2]s"
  target = reverse(local.member_names)[0] // last cluster member
}

resource "incus_instance" "instance2" {
  name   = "%[1]s-2"
  image  = "%[2]s"
  target = local.member_names[0] // first cluster member
}
	`, name, acctest.TestImage)
}

func testAccInstance_project(projectName string, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_project" "project1" {
  name   = "%s"
  config = {
    "features.images"   = false
    "features.profiles" = false
  }
}

resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
  project = incus_project.project1.name
}
	`, projectName, instanceName, acctest.TestImage)
}

func testAccInstance_removeProject_1(projectName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_project" "project1" {
  name = "%s"
  config = {
	"features.images"   = false
	"features.profiles" = false
  }
}

resource "incus_instance" "instance1" {
  name    = "%s"
  image   = "%s"
  project = incus_project.project1.name
}
	`, projectName, instanceName, acctest.TestImage)
}

func testAccInstance_removeProject_2(projectName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_project" "project1" {
  name = "%s"
}

resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
}
	`, projectName, instanceName, acctest.TestImage)
}

func testAccInstance_sourceInstance(projectName, sourceInstanceName string, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_project" "project1" {
  name = "%[1]s"
  config = {
	"features.images"   = false
	"features.profiles" = false
  }
}

resource "incus_instance" "instance1" {
  project = incus_project.project1.name
  name  = "%[2]s"
  image = "%[4]s"

  config = {
    "limits.memory" = "512MiB"
  }
}

resource "incus_instance" "instance2" {
  project = incus_project.project1.name
  name  = "%[3]s"

  source_instance = {
    project = incus_project.project1.name
    name    = incus_instance.instance1.name
  }
}
	`, projectName, sourceInstanceName, instanceName, acctest.TestImage)
}

func testAccInstance_sourceInstanceWithSnapshot(projectName, sourceInstanceName string, snapshotName string, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_project" "project1" {
  name = "%[1]s"
  config = {
	"features.images"   = false
	"features.profiles" = false
  }
}

resource "incus_instance" "instance1" {
  project = incus_project.project1.name
  name  = "%[2]s"
  image = "%[5]s"
}

resource "incus_instance_snapshot" "snapshot1" {
  name     = "%[3]s"
  instance = incus_instance.instance1.name
  stateful = false
  project  = incus_project.project1.name
}

resource "incus_instance" "instance2" {
  project = incus_project.project1.name
  name  = "%[4]s"

  source_instance = {
    project  = incus_project.project1.name
    name     = incus_instance.instance1.name
    snapshot = incus_instance_snapshot.snapshot1.name
  }
}
	`, projectName, sourceInstanceName, snapshotName, instanceName, acctest.TestImage)
}

func testAccInstance_sourceFileExportInstance(sourceInstanceName, backupFile string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%[1]s"
  image = "%[2]s"

  running = false

  config = {
    "limits.memory" = "512MiB"
  }
}

resource "null_resource" "export_instance1" {
  provisioner "local-exec" {
    command = "incus export ${incus_instance.instance1.name} %[3]s"
  }
}
`, sourceInstanceName, acctest.TestImage, backupFile)
}

func testAccInstance_sourceFile(instanceName, backupFile string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%[1]s"
  source_file = "%[2]s"

  running = false
}
`, instanceName, backupFile)
}

func testAccInstance_sourceFileWithStorage(instanceName, backupFile string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%[1]s"
  source_file = "%[2]s"

  device {
    name = "storage"
    type = "disk"
    properties = {
      "path" = "/"
      "pool" = "default"
    }
  }

  running = true
}
`, instanceName, backupFile)
}

func testAccInstance_sourceFile_fileUploadContent(instanceName, backupFile string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%[1]s"
  source_file = "%[2]s"

  file {
    content            = "Hello, World!\n"
    target_path        = "/foo/bar.txt"
    mode               = "0644"
    create_directories = true
  }
}
`, instanceName, backupFile)
}

func testAccInstance_waitForAgent(name string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"
	type = "virtual-machine"

	config = {
		"security.secureboot" = false
	}

	wait_for {
		type = "agent"
	}
}
	`, name, acctest.TestImage)
}

func testAccInstance_waitForDelay(name string, delay string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

	wait_for {
		type  = "delay"
		delay = "%s"
	}
}
	`, name, acctest.TestImage, delay)
}

func testAccInstance_waitForDelayInProject(projectName, instanceName, delay string) string {
	return fmt.Sprintf(`
resource "incus_project" "project1" {
  name          = "%s"
  description   = "Terraform provider test project"
  force_destroy = true

  config = {
	"features.images"   = true
	"features.profiles" = false
  }
}

resource "incus_instance" "instance1" {
  name    = "%s"
  image   = "%s"
  project = incus_project.project1.name

	wait_for {
		type  = "delay"
		delay = "%s"
	}
}
	`, projectName, instanceName, acctest.TestImage, delay)
}

func testAccInstance_waitForCloudInit(name string, instanceType string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "images:ubuntu/24.04/cloud"
  type = "%s"

  config = {
    "user.user-data" = "#cloud-config\nwrite_files:\n  - path: /tmp/terraform-provider-incus-cloud-init\n    content: ok\n"
  }

	wait_for {
		type = "cloud-init"
	}
}
	`, name, instanceType)
}

func testAccInstance_waitForIPv4(networkName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_network" "network1" {
  name = "%s"

  config = {
    "ipv4.address" = "10.150.18.1/24"
		"ipv6.address" = "none"
  }
}

resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  config = {
    "user.access_interface" = "eth0"
  }

	wait_for {
		type = "ipv4"
		nic = "eth0"
	}

  device {
    name = "eth0"
    type = "nic"

    properties = {
      nictype        = "bridged"
      parent         = "${incus_network.network1.name}"
      "ipv4.address" = "10.150.18.200"
    }
  }
}
	`, networkName, instanceName, acctest.TestImage)
}

func testAccInstance_waitForIPv6(networkName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_network" "network1" {
  name = "%s"

  config = {
    "ipv4.address" = "none"
    "ipv6.address" = "fd42:1000:1000:1000::1/64"
  }
}

resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  config = {
    "user.access_interface" = "eth0"
  }

	wait_for {
		type = "ipv6"
		nic  = "eth0"
	}

  device {
    name = "eth0"
    type = "nic"

    properties = {
      nictype = "bridged"
      parent  = "${incus_network.network1.name}"
    }
  }
}
	`, networkName, instanceName, acctest.TestImage)
}

func testAccInstance_execOnChangeCreateFile(instanceName, description string) string {
	filePath := fmt.Sprintf("/tmp/exec-on-change-%s", instanceName)
	command := fmt.Sprintf("echo created > %s", filePath)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "on-change" = {
      command = ["/bin/sh", "-lc", "%s"]
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description, command)
}

func testAccInstance_execOnChangeVerifyFile(instanceName, description string) string {
	filePath := fmt.Sprintf("/tmp/exec-on-change-%s", instanceName)
	command := fmt.Sprintf("test -f %s", filePath)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "on-change" = {
      command = ["/bin/sh", "-lc", "%s"]
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description, command)
}

func testAccInstance_execOnChangeGuard(instanceName, description string) string {
	// Guard fails if exec re-runs.
	guardPath := fmt.Sprintf("/tmp/exec-on-change-guard-%s", instanceName)
	guardCommand := fmt.Sprintf("if [ -f %s ]; then exit 1; fi; touch %s", guardPath, guardPath)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "on-change" = {
      command = ["/bin/sh", "-lc", "%s"]
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description, guardCommand)
}

func testAccInstance_execOnChangeSuccess(instanceName, description string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "on-change" = {
      command = ["/bin/sh", "-lc", "true"]
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description)
}

func testAccInstance_execOnChangeFail(instanceName, description string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "on-change" = {
      command = ["/bin/sh", "-lc", "exit 1"]
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description)
}

func testAccInstance_execOnceCreateFile(instanceName, description string) string {
	filePath := fmt.Sprintf("/tmp/exec-once-%s", instanceName)
	command := fmt.Sprintf("touch %s", filePath)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "once" = {
      command = ["/bin/sh", "-lc", "%s"]
      trigger = "once"
    }
  }
}
`, instanceName, acctest.TestImage, description, command)
}

func testAccInstance_execOnceVerifyAndGuard(instanceName, description string) string {
	filePath := fmt.Sprintf("/tmp/exec-once-%s", instanceName)
	guardCommand := fmt.Sprintf("if [ -f %s ]; then exit 1; fi; touch %s", filePath, filePath)
	verifyCommand := fmt.Sprintf("test -f %s", filePath)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "once" = {
      command = ["/bin/sh", "-lc", "%s"]
      trigger = "once"
    }
    "verify" = {
      command = ["/bin/sh", "-lc", "%s"]
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description, guardCommand, verifyCommand)
}

func testAccInstance_execWorkingDirWrite(instanceName, description string) string {
	filePath := fmt.Sprintf("/tmp/exec-working-dir-%s", instanceName)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "working-dir" = {
      command     = ["/bin/sh", "-lc", "pwd > %s"]
      working_dir = "/tmp"
      trigger     = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description, filePath)
}

func testAccInstance_execWorkingDirVerify(instanceName, description string) string {
	filePath := fmt.Sprintf("/tmp/exec-working-dir-%s", instanceName)
	verifyCommand := fmt.Sprintf("grep -qx /tmp %s", filePath)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "working-dir" = {
      command     = ["/bin/sh", "-lc", "%s"]
      working_dir = "/"
      trigger     = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description, verifyCommand)
}

func testAccInstance_execEnvironmentWrite(instanceName, description string) string {
	filePath := fmt.Sprintf("/tmp/exec-env-%s", instanceName)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "environment" = {
      command     = ["/bin/sh", "-lc", "echo $FOO > %s"]
      environment = {
        FOO = "bar"
      }
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description, filePath)
}

func testAccInstance_execEnvironmentVerify(instanceName, description string) string {
	filePath := fmt.Sprintf("/tmp/exec-env-%s", instanceName)
	verifyCommand := fmt.Sprintf("grep -qx bar %s", filePath)

	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name        = "%s"
  image       = "%s"
  description = "%s"

  exec = {
    "environment" = {
      command = ["/bin/sh", "-lc", "%s"]
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage, description, verifyCommand)
}

func testAccInstance_execTimeout(instanceName string) string {
	return fmt.Sprintf(`
resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  exec = {
    "timeout" = {
      command = ["/bin/sh", "-lc", "sleep 5"]
      timeout = "1s"
      trigger = "on_change"
    }
  }
}
`, instanceName, acctest.TestImage)
}

func testAccInstance_waitForIPv4AndIPv6(networkName, instanceName string) string {
	return fmt.Sprintf(`
resource "incus_network" "network1" {
  name = "%s"

  config = {
    "ipv4.address" = "10.150.18.1/24"
    "ipv6.address" = "fd42:1000:1000:1000::1/64"
  }
}

resource "incus_instance" "instance1" {
  name  = "%s"
  image = "%s"

  config = {
    "user.access_interface" = "eth0"
  }

	wait_for {
		type = "ipv4"
		nic  = "eth0"
	}

	wait_for {
		type = "ipv6"
		nic  = "eth0"
	}

  device {
    name = "eth0"
    type = "nic"

    properties = {
      nictype        = "bridged"
      parent         = "${incus_network.network1.name}"
			"ipv4.address" = "10.150.18.200"
    }
  }
}
	`, networkName, instanceName, acctest.TestImage)
}
