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

package orion

import (
	"fmt"
	"os"
	"strings"

	"github.com/containerd/containerd/pkg/cri/annotations"
	"github.com/opencontainers/runtime-spec/specs-go"
)

const (
	DefaultOrionSocketPath = "/var/tmp/orion/comm"
)

func PrepareKataVMLogMounts(spec *specs.Spec) error {
	sandboxLogDir, ok := spec.Annotations[annotations.SandboxLogDir]
	if !ok {
		// TODO(bailian): there should be a log message
		return nil
	}
	orionAuxLogDir := sandboxLogDir + "/orion_aux"
	_ = os.Mkdir(orionAuxLogDir, os.ModePerm)

	spec.Mounts = append(spec.Mounts, specs.Mount{
		Destination: "/var/tmp/orion_aux_logs",
		Type:        "bind",
		Source:      orionAuxLogDir,
		Options:     []string{"rbind", "rslave"},
	})
	return nil
}

func KataModifyOciSpec(ociSpec *specs.Spec) error {
	nvcr := NvidiaContainerRuntime{}

	if err := nvcr.prepareOrionEnv(ociSpec); err != nil {
		return fmt.Errorf("error prepare orion env: %s", err)
	}
	if err := nvcr.AddNVIDIAHook(ociSpec); err != nil {
		return fmt.Errorf("error injecting NVIDIA Container Runtime hook: %s", err)
	}
	if err := nvcr.prepareOrionMounts(ociSpec); err != nil {
		return fmt.Errorf("error prepare orion mounts: %s", err)
	}
	if err := nvcr.prepareNativeMounts(ociSpec); err != nil {
		return fmt.Errorf("error prepare native mounts: %s", err)
	}
	removeOrionCommFromMountsWhenOrionAux(ociSpec)
	return nil
}

func removeOrionCommFromMountsWhenOrionAux(spec *specs.Spec) {
	for i, mount := range spec.Mounts {
		if strings.HasPrefix(mount.Destination, DefaultOrionSocketPath) {
			spec.Mounts = append(spec.Mounts[:i], spec.Mounts[i+1:]...)
			continue
		}
	}
}
