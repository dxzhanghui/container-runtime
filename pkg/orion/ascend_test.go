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
	"encoding/json"
	"strings"
	"testing"

	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/npu"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/npu/dcmi"
)

func TestPrepareAscendNPU(t *testing.T) {
	devices := []npu.VNpuAnnotation{
		{
			AllocationId: "",
			IP:           "172.0.0.1",
			Port:         8080,
			VDevices: []npu.VNpuVDevice{
				{
					VDeviceTemplate: "vir01",
					PhyID:           0,
					VNpuID:          100,
					VGroupID:        1,
				},
			},
		},
	}
	var envVal []string
	for _, device := range devices {
		deviceBytes, err := json.Marshal(device)
		if err != nil {
			t.Fatalf("marshal error: %v", err)
		}
		envVal = append(envVal, string(deviceBytes))
	}

	r := NvidiaContainerRuntime{}
	spec := &specs.Spec{
		Process: &specs.Process{
			Env: []string{"ASCEND_VISIBLE_DEVICES=" + strings.Join(envVal, ",")},
		},
	}
	if err := r.prepareAscendNPU(spec); err != nil {
		t.Fatalf("prepareAscendNPU error: %v", err)
	}
	if len(spec.Hooks.Poststop) != 1 {
		t.Fatalf("incorrect number of Poststop hooks")
	}
	if len(spec.Mounts) != 6 {
		t.Fatalf("incorrect number of Mounts")
	}
	if len(spec.Linux.Devices) != 4 {
		t.Fatalf("incorrect number of Devices")
	}

	if err := dcmi.DestroyVDevice(&dcmi.NpuWorker{}, dcmi.VDevice{
		Template:  "vir01",
		PhyID:     0,
		VdeviceID: 100,
		VgroupID:  0,
	}); err != nil {
		t.Fatalf("DestroyVDevice error: %v", err)
	}

}
