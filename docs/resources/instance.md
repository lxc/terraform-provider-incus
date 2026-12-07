# incus_instance

Manages an Incus instance that can be either a container or virtual machine.

An instance can take a number of configuration and device options. A full reference can be found [here](https://linuxcontainers.org/incus/docs/main/reference/instance_options/).

## Basic Example

```hcl
resource "incus_instance" "instance1" {
  name  = "instance1"
  image = "images:ubuntu/22.04"

  config = {
    "boot.autostart" = true
    "limits.cpu"     = 2
  }
}
```

## Example to Attach a Volume

```hcl
resource "incus_storage_pool" "pool1" {
  name   = "mypool"
  driver = "zfs"
}

resource "incus_storage_volume" "volume1" {
  name = "myvolume"
  pool = incus_storage_pool.pool1.name
}

resource "incus_instance" "instance1" {
  name  = "instance1"
  image = "ubuntu"

  device {
    name = "volume1"
    type = "disk"

    properties = {
      path   = "/mount/point/in/instance"
      source = incus_storage_volume.volume1.name
      pool   = incus_storage_pool.pool1.name
    }
  }
}
```

## Example to proxy/forward ports

```hcl
resource "incus_instance" "instance2" {
  name      = "instance2"
  image     = "ubuntu"
  profiles  = ["default"]
  ephemeral = false

  device {
    name = "http"
    type = "proxy"

    properties = {
      # Listen on Incus host's TCP port 80
      listen = "tcp:0.0.0.0:80"
      # And connect to the instance's TCP port 80
      connect = "tcp:127.0.0.1:80"
    }
  }
}
```

## Example to create a new instance from an existing instance

```hcl
resource "incus_instance" "instance1" {
  project = "default"
  name    = "instance1"
  image   = "images:debian/12"
}

resource "incus_instance" "instance2" {
  project = "default"
  name    = "instance2"

  source_instance = {
    project = "default"
    name    = "instance1"
  }
}
```

## Example to create a new instance from an instance backup

```hcl
resource "incus_instance" "instance1" {
  project     = "default"
  name        = "instance1"
  source_file = "/path/to/backup.tar.gz"
}
```

## Example to create a new instance from an instance backup with storage

In order to provide the storage pool name for an instance, which is created
from a backup exactly one `device` configuration of `type = "disk"` might be
provided. The name of the pool is given as the `pool` attribute in
`properties`. Additionally the property `path = "/"` is required.

```hcl
resource "incus_instance" "instance1" {
  project     = "default"
  name        = "instance1"
  source_file = "/path/to/backup.tar.gz"

  device {
    name = "storage"
    type = "disk"

    properties = {
      path = "/"
      pool = "pool-name"
    }
  }
}
```

## Example of waiting for the Incus agent in a virtual machine

```hcl
resource "incus_instance" "instance1" {
  project = "default"
  name    = "instance1"
  image   = "images:debian/12"
  type    = "virtual-machine"

  wait_for {
    type = "agent"
  }
}
```

## Example of running exec commands

```hcl
resource "incus_instance" "instance1" {
  name  = "instance1"
  image = "images:debian/12"

  file {
    content            = var.ssh_pubkey
    target_path        = "/root/.ssh/authorized_keys"
    uid                = 0
    gid                = 0
    mode               = "0600"
    create_directories = true
  }

  exec = {
    "00-install-ssh" = {
      command = ["apt-get", "update"]
      trigger = "once"
    }

    "01-install-ssh" = {
      command = ["apt-get", "install", "-y", "openssh-server"]
      timeout = "5m"
      trigger = "once"
    }

    "10-restart-ssh" = {
      command = ["systemctl", "restart", "ssh"]
    }
  }
}
```

## Example of waiting for cloud-init to complete

```hcl
resource "incus_instance" "instance1" {
  project = "default"
  name    = "instance1"
  image   = "images:ubuntu/24.04/cloud"

  wait_for {
    type = "cloud-init"
  }
}
```

## Example of waiting for a certain time period

```hcl
resource "incus_instance" "instance1" {
  project = "default"
  name    = "instance1"
  image   = "images:debian/12"

  wait_for {
    type  = "delay"
    delay = "30s"
  }
}
```

## Example of waiting for the IPv4 network to be ready

```hcl
resource "incus_instance" "instance1" {
  project = "default"
  name    = "instance1"
  image   = "images:debian/12"

  wait_for {
    type = "ipv4"
  }
}
```

## Example of waiting for the IPv6 network to be ready on a specific network interface

```hcl
resource "incus_instance" "instance1" {
  project = "default"
  name    = "instance1"
  image   = "images:debian/12"

  wait_for {
    type = "ipv6"
    nic  = "eth0"
  }
}
```

## Example of waiting for the IPv4 and IPv6 network to be ready on a specific network interface

```hcl
resource "incus_instance" "instance1" {
  project = "default"
  name    = "instance1"
  image   = "images:debian/12"

  wait_for {
    type = "ipv4"
    nic  = "eth0"
  }

  wait_for {
    type = "ipv6"
    nic  = "eth0"
  }
}
```

## Argument Reference

* `name` - **Required** - Name of the instance.

* `image` - *Optional* - Base image from which the instance will be created. Must
  specify [an image accessible from the provider remote](https://linuxcontainers.org/incus/docs/main/reference/image_servers/).

* `source_file` - *Optional* - The souce backup file from which the instance should be restored. For handling of storage pool, see examples.

* `source_instance` - *Optional* - The source instance from which the instance will be created. See reference below.

* `description` - *Optional* - Description of the instance.

* `type` - *Optional* - Instance type. Can be `container`, or `virtual-machine`. Defaults to `container`.

* `ephemeral` - *Optional* - Boolean indicating if this instance is ephemeral. Defaults to `false`.

* `running` - *Optional* - Boolean indicating whether the instance should be started (running). Defaults to `true`.

* `timeouts` - *Optional* - Time limits for the operations. See reference below.

* `wait_for` - *Optional* - WaitFor definition. See reference below.
  If `running` is set to false or instance is already running (on update), this value has no effect.

* `profiles` - *Optional* - List of Incus config profiles to apply to the new
  instance. Profile `default` will be applied if profiles are not set (are `null`).
  However, if an empty array (`[]`) is set as a value, no profiles will be applied.

* `device` - *Optional* - Device definition. See reference below.

* `file` - *Optional* - File to upload to the instance. See reference below.

* `exec` - *Optional* - Map of exec commands to run on the instance. See reference below.

* `config` - *Optional* - Map of key/value pairs of
  [instance config settings](https://linuxcontainers.org/incus/docs/main/reference/instance_options/).

* `project` - *Optional* - Name of the project where the instance will be spawned.

* `remote` - *Optional* - The remote in which the resource will be created. If
  not provided, the provider's default remote will be used.

* `target` - *Optional* - Specify a target node in a cluster. Changing it moves
  the instance to the new target. A running instance is stopped for the move
  and started again afterwards.

* `architecture` - *Optional* - The instance architecture (e.g. x86_64, aarch64). See [Architectures](https://linuxcontainers.org/incus/docs/main/architectures/) for all possible values.

The `source_instance` block supports:

* `project` - **Required** - Name of the project in which the source instance exists.

* `name` - **Required** - Name of the source instance.

* `snapshot`- *Optional* - Name of the snapshot of the source instance

The `wait_for` block supports:

* `type` - **Required** - Type for what should be waited for. Can be `agent`, `cloud-init`, `delay`, `ipv4`, `ipv6` or `ready`.

* `delay` - *Optional* - Delay time that should be waited for when type is `delay`, e.g. `30s`.

* `nic` - *Optional* - Network interface that should be waited for when type is `ipv4` or `ipv6`.

The `device` block supports:

* `name` - **Required** - Name of the device.

* `type` - **Required** - Type of the device Must be one of none, disk, nic,
  unix-char, unix-block, usb, gpu, infiniband, proxy, unix-hotplug, tpm, pci.

* `properties`- **Required** - Map of key/value pairs of
  [device properties](https://linuxcontainers.org/incus/docs/main/reference/devices/).

The `file` block supports:

* `content` - **Required** unless content_base64 or source_path is used* - The *contents* of the file.
  Use the `file()` function to read in the content of a file from disk.

* `content_base64` - **Required** unless content or source_path is used* - The base64-encoded
  *contents* of the file, decoded before upload. Use this for binary content, for example with
  the `filebase64()` function.

* `source_path` - **Required** unless content or content_base64 is used* - The source path to a file to
  copy to the instance.

* `target_path` - **Required** - The absolute path of the file on the instance,
  including the filename.

* `uid` - *Optional* - The UID of the file. Must be an unquoted integer.

* `gid` - *Optional* - The GID of the file. Must be an unquoted integer.

* `mode` - *Optional* - The octal permissions of the file, must be quoted. Defaults to `0755`.

* `create_directories` - *Optional* - Whether to create the directories leading
  to the target if they do not exist.

* `directory_mode` - *Optional* - The octal permissions of the directories created
  by `create_directories`, must be quoted. Defaults to `0755`.

The `exec` block supports:

* `command` - **Required** - Command to execute as a list of strings where the first
  element is the executable and the rest are arguments.

* `environment` - *Optional* - Map of environment variables to set for the command.

* `working_dir` - *Optional* - Working directory for the command.

* `uid` - *Optional* - The UID to run the command as.

* `gid` - *Optional* - The GID to run the command as.

* `timeout` - *Optional* - Timeout for the command, e.g. `30s` or `5m`.

* `trigger` - *Optional* - When to run the command. Supported values are `on_change`,
  and `once`. Defaults to `on_change`.

Exec entries run in lexicographic key order, after any file uploads. Exec commands
require the instance to be running. For virtual machines, an Incus agent must be
available before exec commands can run.

The `timeouts` block supports:

* `create` - *Optional* - Time limit for the creation of the instance, e.g. `30m`.

* `update` - *Optional* - Time limit for the update of the instance.

* `delete` - *Optional* - Time limit for the deletion of the instance.

If a value is not set, the operation has no time limit, and each wait for the
instance to start, stop or get ready stops after 3 minutes. If a value is set, it
applies to the full operation, and replaces the limit of 3 minutes. A copy of an
image or instance that is in progress does not stop at the limit: the operation
fails after the copy.

## Attribute Reference

The following attributes are exported:

* `ipv4_address` - The IPv4 Address of the instance. See Instance Network
  Access for more details.

* `ipv6_address` - The IPv6 Address of the instance. See Instance Network
  Access for more details.

* `mac_address` - The MAC address of the detected NIC. See Instance Network
  Access for more details.

* `status` - The status of the instance.

* `interfaces` - Map of all instance network interfaces (excluding loopback device). The map key represents the name of the network device (from Incus configuration).

## Instance Network Access

If your instance has multiple network interfaces, you can specify which one
Terraform should report the IP addresses of. If you do not specify an interface,
Terraform will use the first address from the best interface detected.

To specify an interface, do the following:

```hcl
resource "incus_instance" "instance1" {
  name     = "instance1"
  image    = "images:alpine/edge/amd64"
  profiles = ["default"]

  config = {
    "user.access_interface" = "eth0"
  }
}
```

## Importing

Import ID syntax: `[<remote>:][<project>/]<name>[,image=<image>]`

* `<remote>` - *Optional* - Remote name.
* `<project>` - *Optional* - Project name.
* `<name>` - **Required** - Instance name.
* `image=<image>` - *Optional* - The image used by the instance.

~> **Warning:** Importing the instance without specifying `image` will lead to its replacement
   upon the next apply, rather than an in-place update.

### Import example

Example using terraform import command:

```shell
terraform import incus_instance.myinst proj/c1,image=images:alpine/edge/amd64
```

Example using the import block (only available in Terraform v1.5.0 and later):

```hcl
resource "incus_instance" "myinst" {
  name    = "c1"
  project = "proj"
  image   = "images:alpine/edge/amd64"
}

import {
  to = incus_instance.myinst
  id = "proj/c1,image=images:alpine/edge/amd64"
}
```

## Notes

* The instance resource `config` includes some keys that can be automatically generated by the Incus.
  If these keys are not explicitly defined by the user, they will be omitted from the Terraform
  state and treated as computed values.
  * `image.*`
  * `volatile.*`
