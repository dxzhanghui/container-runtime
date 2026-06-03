/*
Copyright 2023 BaiLian.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"

	"github.com/kata-containers/kata-containers/src/runtime/pkg/oci"
	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/orion"
)

const (
	KataHook HookAction = "katahook"
)

func doPrecreate() error {
	ociSpec := &specs.Spec{}
	if err := json.NewDecoder(os.Stdin).Decode(ociSpec); err != nil {
		return fmt.Errorf("could not decode OCI spec: %w", err)
	}

	containerTyp, err := oci.ContainerType(*ociSpec)
	if err != nil {
		return fmt.Errorf("error getting containerTyp: %w", err)
	}
	if containerTyp.IsSandbox() {
		if err := orion.PrepareKataVMLogMounts(ociSpec); err != nil {
			return fmt.Errorf("error prepare vm logs mount: %w", err)
		}
		// only containers and singleContainers need orion client
		if containerTyp.IsCriSandbox() {
			printOciSpec(ociSpec)
			return nil
		}
	}

	if err := orion.KataModifyOciSpec(ociSpec); err != nil {
		return fmt.Errorf("error exec precreate command: %w", err)
	}

	bundle, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get bundlepath: %w", err)
	}
	if ociSpec.Process == nil {
		ociSpec.Process = &specs.Process{}
	}
	container := containerConfig{
		Pid:         0,
		ContainerID: "none",
		Rootfs:      fmt.Sprintf("%s/rootfs", bundle),
		Env:         getEnvMap(ociSpec.Process.Env),
		Nvidia:      nil,
		BundlePath:  bundle,
	}
	if enableOrion(container) {
		if err := doOrionHook(&container, PrestartAction); err != nil {
			fault(err)
		}
	}

	printOciSpec(ociSpec)
	return nil
}

func printOciSpec(ociSpec *specs.Spec) {
	data, err := json.Marshal(ociSpec)
	if err != nil {
		log.Panicln(fmt.Errorf("json marshal error: %w", err))
	}
	fmt.Println(string(data))
}

func doKataPrestart() error {
	stat := getHookState()

	mkdirCmd := exec.Command("/bin/bash", "-c", fmt.Sprintf("mkdir -p /var/tmp/orion/comm %s/rootfs/var/tmp/orion/comm", stat.getBundlePath()))
	if err := mkdirCmd.Run(); err != nil {
		return fmt.Errorf("failed to mkdir orion/comm: %w", err)
	}

	mountOrionSockCmd := exec.Command("/bin/bash", "-c", fmt.Sprintf("mount --bind /var/tmp/orion/comm %s/rootfs/var/tmp/orion/comm", stat.getBundlePath()))
	if err := mountOrionSockCmd.Run(); err != nil {
		return fmt.Errorf("failed to mount orion.sock: %w", err)
	}

	remountShmCmd := exec.Command("/bin/bash", "-c", "mount -t tmpfs -o remount,size=10G /dev/shm")
	if err := remountShmCmd.Run(); err != nil {
		return fmt.Errorf("failed to resize /dev/shm: %w", err)
	}

	startOrionAuxCmd := exec.Command("/bin/bash", "-c", "systemctl start orion")
	if err := startOrionAuxCmd.Run(); err != nil {
		return fmt.Errorf("failed to start orion_aux: %w", err)
	}
	return nil
}
