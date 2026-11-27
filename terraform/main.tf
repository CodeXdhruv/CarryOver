terraform {
  required_version = ">= 1.5.0"
  required_providers {
    docker = {
      source  = "kreuzwerker/docker"
      version = "~> 3.0"
    }
  }
}

provider "docker" {}

variable "bundle_path" {
  description = "Host path to the Carryover USB/backup bundle"
  type        = string
  default     = ""
}

locals {
  bundle_path = var.bundle_path != "" ? var.bundle_path : "${path.module}/../dist"
}

resource "docker_image" "ubuntu_old" {
  name         = "ubuntu:22.04"
  keep_locally = true
}

resource "docker_image" "fedora_new" {
  name         = "fedora:40"
  keep_locally = true
}

resource "docker_image" "arch_new" {
  name         = "archlinux:latest"
  keep_locally = true
}

resource "docker_container" "old_os_ubuntu" {
  name    = "carryover-lab-ubuntu-old"
  image   = docker_image.ubuntu_old.image_id
  command = ["sleep", "infinity"]
  volumes {
    host_path      = abspath(local.bundle_path)
    container_path = "/carryover-bundle"
  }
}

resource "docker_container" "new_os_fedora" {
  name    = "carryover-lab-fedora-new"
  image   = docker_image.fedora_new.image_id
  command = ["sleep", "infinity"]
  volumes {
    host_path      = abspath(local.bundle_path)
    container_path = "/carryover-bundle"
  }
}

resource "docker_container" "new_os_arch" {
  name    = "carryover-lab-arch-new"
  image   = docker_image.arch_new.image_id
  command = ["sleep", "infinity"]
  volumes {
    host_path      = abspath(local.bundle_path)
    container_path = "/carryover-bundle"
  }
}

output "lab_containers" {
  value = {
    old_ubuntu = docker_container.old_os_ubuntu.name
    new_fedora = docker_container.new_os_fedora.name
    new_arch   = docker_container.new_os_arch.name
  }
}
