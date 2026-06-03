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
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"time"

	"github.com/juju/fslock"
	"github.com/opencontainers/runtime-spec/specs-go"
	"gitlab.yellow.virtaitech.com/orion-k8s-integration/orionctl/v3"
	"gitlab.yellow.virtaitech.com/orion-k8s-integration/orionctl/v3/api"

	"github.com/NVIDIA/orion-container-runtime/pkg/common"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/npu"
)

func (r NvidiaContainerRuntime) prepareAscendNPU(spec *specs.Spec) error {
	devices := getDeviceInfo(spec.Process.Env)
	for _, device := range devices {
		slog.Debug(fmt.Sprintf("get device:%v with deviceType:%s and deviceIds:%v", device, device.DeviceType, device.DeviceIDs))
		if device == nil || device.DeviceType != "NPU" {
			continue
		}
		// slog.Info(fmt.Sprintf("prepareAscendNPU"))
		slog.Debug(fmt.Sprintf("prepareAscendNPU get device:%v with deviceType:%s and deviceIds:%v", device, device.DeviceType, device.DeviceIDs))

		exist, envVal := common.GetLastProcessEnv(spec.Process.Env, "ORION_DEVICE_TYPE")
		slog.Debug(fmt.Sprintf("prepareAscendNPU get  ORION_DEVICE_TYPE:%v:%s", exist, envVal))
		if exist && envVal != device.DeviceType {
			slog.Warn(fmt.Sprintf("prepareAscendNPU ORION_DEVICE_TYPE:%s mismatch with deviceType:%s", envVal, device.DeviceType))
			continue
		}

		if err := InitOrionController(); err != nil {
			return fmt.Errorf("init controller error: %w", err)
		}

		if device.DeviceIDs[0] == "" {
			continue
		}

		vDevices, err := getVNpuDevicesByDeviceInfo(device)
		if err != nil {
			// return fmt.Errorf("can't parse vdevice message: %w", err)
			slog.Info(fmt.Sprintf("card:%v prepare to be allocated", device.DeviceIDs))
			handler := npu.NewAscendHandler(device.DeviceType, vDevices.VDevices)
			servers, err := getCurrentAllServer()
			if err != nil {
				slog.Error(fmt.Sprintf("get all servers failed with error:%v", err))
				return err
			}
			if err := handler.AddPhysicalMountsAndDevices(spec, device.DeviceIDs, servers); err != nil {
				return fmt.Errorf("failed to add mounts and devices to spec: %w", err)
			}
		} else {
			slog.Debug(fmt.Sprintf("prepareAscendNPU get vDevices:%v", vDevices))

			handler := npu.NewAscendHandler(device.DeviceType, vDevices.VDevices)

			if err := cleanVDevices(handler, vDevices); err != nil {
				return fmt.Errorf("faield to clean vdevices: %w", err)
			}

			hookPath, err := getHookPath()
			if err != nil {
				return fmt.Errorf("failed to get orion hook: %w", err)
			}
			slog.Debug(fmt.Sprintf("prepareAscendNPU get hookPath:%s", hookPath))

			if err := handler.AddHook(spec, hookPath, vDevices.AllocationId); err != nil {
				slog.Error(fmt.Sprintf("faield to add hook to spec: %w", err))
				return fmt.Errorf("faield to add hook to spec: %w", err)
			}

			if err := handler.AddMountsAndDevices(spec); err != nil {
				return fmt.Errorf("failed to add mounts and devices to spec: %w", err)
			}

			if err := orionConfirm(vDevices.AllocationId, vDevices); err != nil {
				return fmt.Errorf("cannot confirm: %w, AllocationID: %s", err, vDevices.AllocationId)
			}
		}
	}

	return nil
}

func cleanVDevices(handler npu.DeviceHandler, vdevice npu.VNpuAnnotation) error {
	lock := fslock.New("/etc/orion/ascend.lock")
	if err := lock.LockWithTimeout(time.Second * 10); err != nil {
		return fmt.Errorf("failed to get fslock: %w", err)
	}
	defer func() {
	retry:
		if err := lock.Unlock(); err != nil {
			slog.Warn(fmt.Sprintf("unlock ascend fslock: %s", err))
			goto retry
		}
	}()
	server, err := getCurrentOrionServer(vdevice)
	if err != nil {
		return fmt.Errorf("failed to get server message: %w", err)
	}
	return handler.CleanVDevices(server.OrionXUsedVIndexes)
}

func getCurrentOrionServer(vdevice npu.VNpuAnnotation) (*api.FullServerInfoDto, error) {
	vdeviceCli := &orionctl.OrionVDevices{}
	servers, err := vdeviceCli.GetServers()
	if err != nil {
		return nil, err
	}
	var serverIPs []string
	for _, server := range servers {
		serverIPs = append(serverIPs, server.IP)
		if server.IP == vdevice.IP {
			return server, nil
		}
	}
	return nil, fmt.Errorf("cannot find server: %s; serverIPs: %v", vdevice.IP, serverIPs)
}

func getCurrentAllServer() ([]*api.FullServerInfoDto, error) {
	vdeviceCli := &orionctl.OrionVDevices{}
	servers, err := vdeviceCli.GetServers()
	if err != nil {
		return nil, err
	}
	return servers, nil
}

func getVNpuDevicesByDeviceInfo(info *DeviceInfo) (npu.VNpuAnnotation, error) {
	for _, device := range info.DeviceIDs {
		var res npu.VNpuAnnotation
		if err := json.Unmarshal([]byte(device), &res); err != nil {
			return npu.VNpuAnnotation{}, fmt.Errorf("incorrect format: %w", err)
		}
		return res, nil
	}
	return npu.VNpuAnnotation{}, nil
}

func getHookPath() (string, error) {
	path, err := exec.LookPath("orion-container-runtime-hook")
	if err != nil {
		path = common.OrionHookPath
		_, err = os.Stat(path)
		if err != nil {
			return "", err
		}
	}
	return path, nil
}

func InitOrionController() error {
	config, err := common.LoadOrionConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	orionctl.InitOrionAddrAndBaseHeader(config.OrionController.Addr, config.OrionController.Token)
	return nil
}

func orionConfirm(id string, info npu.VNpuAnnotation) error {
	vdeviceCli := &orionctl.OrionVDevices{}
	for _, device := range info.VDevices {
		if device.VDeviceTemplate != "" {
			if err := vdeviceCli.Confirm(id, &api.ConfirmRequest{
				IP:     info.IP,
				Port:   int(info.Port),
				PIndex: int(device.PhyID),
				VIndex: int(device.VNpuID),
			}); err != nil {
				return err
			}
		}
	}
	return nil
}
