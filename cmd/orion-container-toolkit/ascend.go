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
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"gitlab.yellow.virtaitech.com/orion-k8s-integration/orionctl/v3"
	"gitlab.yellow.virtaitech.com/orion-k8s-integration/orionctl/v3/api"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/npu"
	"github.com/NVIDIA/orion-container-runtime/pkg/orion"
)

func doDestroyAscendVDevice(args []string) error {
	if len(args) < 3 {
		return fmt.Errorf("args is wrong: %v", args)
	}
	phyIDStr, vDeviceIDStr := args[1], args[2]

	if phyIDStr == "" || vDeviceIDStr == "" {
		return fmt.Errorf("args is wrong: %v", args)
	}

	phyID, err := strconv.ParseInt(phyIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("faield to parse cardID: %w", err)
	}

	vDeviceID, err := strconv.ParseInt(vDeviceIDStr, 10, 64)
	if err != nil {
		return fmt.Errorf("faield to parse vDeviceID: %w", err)
	}

	handler := npu.NewAscendHandler("NPU", []npu.VNpuVDevice{
		{
			VDeviceTemplate: "",
			PhyID:           phyID,
			VNpuID:          vDeviceID,
			VGroupID:        0,
		},
	})
	if err := handler.DestroyVDevice(); err != nil {
		return fmt.Errorf("failed to destory vdevices: %w", err)
	}
	slog.Info(fmt.Sprintf("toolkit destroy ascend vdevice with phyID:%d vdeviceId:%d", phyID, vDeviceID))
	return nil
}

func doUpdateAscendContainer(args []string, container containerConfig) error {
	if len(args) < 2 {
		return fmt.Errorf("args is wrong: %v", args)
	}
	allocationID := args[1]

	if err := orion.InitOrionController(); err != nil {
		return fmt.Errorf("init controller error: %w", err)
	}

	containerID := container.ContainerID
	if len(container.ContainerID) != 64 {
		slog.Warn(fmt.Sprintf("failed to get container id, using rootfs path value: %v", container.ContainerID))
		rootArr := strings.Split(container.Rootfs, "/")
		containerID = rootArr[len(rootArr)-2]
	}
	vdeviceCli := &orionctl.OrionVDevices{}
	return vdeviceCli.UpdateAllocation(allocationID, &api.UpdateAllocationRequest{
		Data: map[string]interface{}{
			"container_id": containerID,
		},
	})
}
