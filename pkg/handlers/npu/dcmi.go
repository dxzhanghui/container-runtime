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

package npu

import (
	"fmt"
	"log/slog"
	"strings"

	"github.com/opencontainers/runtime-spec/specs-go"
	"gitlab.yellow.virtaitech.com/orion-k8s-integration/orionctl/v3/api"

	"github.com/NVIDIA/orion-container-runtime/pkg"
	"github.com/NVIDIA/orion-container-runtime/pkg/common"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/npu/dcmi"
)

const (
	maxCommandLength        = 65535
	DestroyAscend           = "destroy_ascend"
	UpdateAscendContainerID = "update_ascend_container_id"
)

type VNpuAnnotation struct {
	AllocationId string        `json:"allocation_id"`
	IP           string        `json:"ip"`
	Port         int64         `json:"port"`
	VDevices     []VNpuVDevice `json:"vdevices"`
}

type VNpuVDevice struct {
	VDeviceTemplate string `json:"vdevice_template"`
	PhyID           int64  `json:"phy_id"`
	VNpuID          int64  `json:"vnpu_id"`
	VGroupID        int64  `json:"vgroup_id"`
}

type DeviceHandler struct {
	deviceType string
	devices    []VNpuVDevice
}

var _ handlers.NativeDeviceHandler = (*DeviceHandler)(nil)

func NewAscendHandler(deviceTyp string, devices []VNpuVDevice) DeviceHandler {
	return DeviceHandler{
		deviceType: deviceTyp,
		devices:    devices,
	}
}

func (d *DeviceHandler) DeviceType() string {
	return d.deviceType
}

func (d *DeviceHandler) DeviceIDToMounts(spec *specs.Spec, deviceID []string) (devs map[string]string, tools map[string]string) {
	//TODO implement me
	panic("implement me")
}

func (d *DeviceHandler) AddHook(spec *specs.Spec, hookPath string, allocationID string) error {
	if spec.Hooks == nil {
		spec.Hooks = &specs.Hooks{}
	}
	if len(d.devices) == 0 {
		return nil
	}
	slog.Debug(fmt.Sprintf("hook: has device:%v", d.devices))
	for _, device := range d.devices {
		if isVDevice(device) {
			vdevice := vdeviceToDcmiVdevice(device)
			slog.Debug(fmt.Sprintf("hook: get vdevice:%v", vdevice))

			//clean & release not used vnpu
			err := common.Retry("Add hook clean vdevice", func() error {
				vdeviceIDs, err := d.GetVDeviceIDs(vdevice)
				if err != nil {
					return fmt.Errorf("failed to get vdevice ids: %w", err)
				}
				slog.Info(fmt.Sprintf("hoook get vdeviceIds:%v", vdeviceIDs))
				for _, id := range vdeviceIDs {
					if vdevice.VdeviceID == id {
						if err := dcmi.DestroyVDevice(&dcmi.NpuWorker{}, vdevice); err != nil {
							return fmt.Errorf("failed to delete vdevice: %w", err)
						}
					}
				}
				return nil
			})
			if err != nil {
				return err
			}

			if err := dcmi.CreateVDevice(&dcmi.NpuWorker{}, vdevice); err != nil {
				return fmt.Errorf("create ascend vdevice error: %w", err)
			}
			spec.Hooks.Poststop = append(spec.Hooks.Poststop, specs.Hook{
				Path: hookPath,
				Args: []string{hookPath, DestroyAscend, fmt.Sprintf("%d", vdevice.PhyID), fmt.Sprintf("%d", vdevice.VdeviceID)},
			})
		}
	}
	if allocationID != "" {
		spec.Hooks.Poststart = append(spec.Hooks.Poststart, specs.Hook{
			Path: hookPath,
			Args: []string{hookPath, UpdateAscendContainerID, allocationID},
		})
	}

	return nil
}

func (d *DeviceHandler) AddMountsAndDevices(spec *specs.Spec) error {
	if len(spec.Mounts) > maxCommandLength {
		return fmt.Errorf("too many items in Mounts ")
	}

	if len(d.devices) == 0 {
		return nil
	}

	spec.Mounts = append(spec.Mounts, []specs.Mount{
		{
			Destination: "/usr/local/bin/npu-smi",
			Type:        "bind",
			Source:      "/usr/local/bin/npu-smi",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/usr/local/sbin/npu-smi",
			Type:        "bind",
			Source:      "/usr/local/sbin/npu-smi",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/usr/local/Ascend/driver/lib64/common",
			Type:        "bind",
			Source:      "/usr/local/Ascend/driver/lib64/common",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/usr/local/Ascend/driver/lib64/driver",
			Type:        "bind",
			Source:      "/usr/local/Ascend/driver/lib64/driver",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/etc/ascend_install.info",
			Type:        "bind",
			Source:      "/etc/ascend_install.info",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/usr/local/Ascend/driver/version.info",
			Type:        "bind",
			Source:      "/usr/local/Ascend/driver/version.info",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
	}...)

	davinciManager, err := pkg.DeviceFromPath("/dev/davinci_manager")
	if err != nil {
		return fmt.Errorf("cant get davinci_manager: %w", err)
	}
	devmmSvm, err := pkg.DeviceFromPath("/dev/devmm_svm")
	if err != nil {
		return fmt.Errorf("cant get devmm_svm: %w", err)
	}
	hisiHdc, err := pkg.DeviceFromPath("/dev/hisi_hdc")
	if err != nil {
		return fmt.Errorf("cant get hisi_hdc: %w", err)
	}

	if spec.Linux == nil {
		spec.Linux = &specs.Linux{}
	}
	spec.Linux.Devices = append(spec.Linux.Devices, *davinciManager, *devmmSvm, *hisiHdc)
	if spec.Linux.Resources == nil {
		spec.Linux.Resources = &specs.LinuxResources{}
	}
	spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, []specs.LinuxDeviceCgroup{
		{
			Type:   davinciManager.Type,
			Allow:  true,
			Major:  &davinciManager.Major,
			Minor:  &davinciManager.Minor,
			Access: "rwm",
		},
		{
			Type:   devmmSvm.Type,
			Allow:  true,
			Major:  &devmmSvm.Major,
			Minor:  &devmmSvm.Minor,
			Access: "rwm",
		},
		{
			Type:   hisiHdc.Type,
			Allow:  true,
			Major:  &hisiHdc.Major,
			Minor:  &hisiHdc.Minor,
			Access: "rwm",
		},
	}...)

	for _, device := range d.devices {
		path := fmt.Sprintf("/dev/davinci%d", device.PhyID)
		if isVDevice(device) {
			path = fmt.Sprintf("/dev/vdavinci%d", device.VNpuID)
		}
		vdevice, err := pkg.DeviceFromPath(path)
		if err != nil {
			return fmt.Errorf("cant get vdevice: %w", err)
		}
		if isVDevice(device) {
			vdevice.Path = fmt.Sprintf("/dev/davinci%d", device.VNpuID)
		}
		spec.Linux.Devices = append(spec.Linux.Devices, *vdevice)
		spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
			Type:   vdevice.Type,
			Allow:  true,
			Major:  &vdevice.Major,
			Minor:  &vdevice.Minor,
			Access: "rwm",
		})
	}
	return nil
}

func (d *DeviceHandler) AddPhysicalMountsAndDevices(spec *specs.Spec, deviceIds []string, servers []*api.FullServerInfoDto) error {
	deviceIdList := []string{}
	for _, d := range deviceIds {
		val := strings.Split(d, ",")
		deviceIdList = append(deviceIdList, val...)
	}
	slog.Debug(fmt.Sprintf("AddPhysicalMountsAndDevices get deviceIds:%v and deviceIdList:%v", deviceIds, deviceIdList))
	deviceIds = deviceIdList

	spec.Mounts = append(spec.Mounts, []specs.Mount{
		{
			Destination: "/usr/local/bin/npu-smi",
			Type:        "bind",
			Source:      "/usr/local/bin/npu-smi",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/usr/local/sbin/npu-smi",
			Type:        "bind",
			Source:      "/usr/local/sbin/npu-smi",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/usr/local/Ascend/driver/lib64/common",
			Type:        "bind",
			Source:      "/usr/local/Ascend/driver/lib64/common",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/usr/local/Ascend/driver/lib64/driver",
			Type:        "bind",
			Source:      "/usr/local/Ascend/driver/lib64/driver",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/etc/ascend_install.info",
			Type:        "bind",
			Source:      "/etc/ascend_install.info",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
		{
			Destination: "/usr/local/Ascend/driver/version.info",
			Type:        "bind",
			Source:      "/usr/local/Ascend/driver/version.info",
			Options: []string{
				"rbind",
				"rprivate",
				"ro",
			},
		},
	}...)

	davinciManager, err := pkg.DeviceFromPath("/dev/davinci_manager")
	if err != nil {
		return fmt.Errorf("cant get davinci_manager: %w", err)
	}
	devmmSvm, err := pkg.DeviceFromPath("/dev/devmm_svm")
	if err != nil {
		return fmt.Errorf("cant get devmm_svm: %w", err)
	}
	hisiHdc, err := pkg.DeviceFromPath("/dev/hisi_hdc")
	if err != nil {
		return fmt.Errorf("cant get hisi_hdc: %w", err)
	}

	if spec.Linux == nil {
		spec.Linux = &specs.Linux{}
	}
	spec.Linux.Devices = append(spec.Linux.Devices, *davinciManager, *devmmSvm, *hisiHdc)
	if spec.Linux.Resources == nil {
		spec.Linux.Resources = &specs.LinuxResources{}
	}
	spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, []specs.LinuxDeviceCgroup{
		{
			Type:   davinciManager.Type,
			Allow:  true,
			Major:  &davinciManager.Major,
			Minor:  &davinciManager.Minor,
			Access: "rwm",
		},
		{
			Type:   devmmSvm.Type,
			Allow:  true,
			Major:  &devmmSvm.Major,
			Minor:  &devmmSvm.Minor,
			Access: "rwm",
		},
		{
			Type:   hisiHdc.Type,
			Allow:  true,
			Major:  &hisiHdc.Major,
			Minor:  &hisiHdc.Minor,
			Access: "rwm",
		},
	}...)

	for _, deviceId := range deviceIds {
		for _, server := range servers {
			for _, native := range server.Status.NativeDevices {
				slog.Debug(fmt.Sprintf("get npu native deviceId:%s nativeDevices deviceId:%s and index:%d", deviceId, native.DeviceID, native.Index))
				if deviceId == native.DeviceID {
					deviceIndex := native.Index
					slog.Info(fmt.Sprintf("get npu native deviceId:%s and index:%d", deviceId, deviceIndex))

					path := fmt.Sprintf("/dev/davinci%d", deviceIndex)
					vdevice, err := pkg.DeviceFromPath(path)
					if err != nil {
						return fmt.Errorf("cant get vdevice: %w", err)
					}
					spec.Linux.Devices = append(spec.Linux.Devices, *vdevice)
					spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
						Type:   vdevice.Type,
						Allow:  true,
						Major:  &vdevice.Major,
						Minor:  &vdevice.Minor,
						Access: "rwm",
					})

				}
			}
			for _, orionDevice := range server.Status.OrionXDevices {
				slog.Debug(fmt.Sprintf("get npu orionx deviceId:%s orionxDevices deviceId:%s and index:%d", deviceId, orionDevice.DeviceID, orionDevice.Index))
				if deviceId == orionDevice.DeviceID {
					deviceIndex := orionDevice.Index
					slog.Info(fmt.Sprintf("get npu orionx deviceId:%s and index:%d", deviceId, deviceIndex))

					path := fmt.Sprintf("/dev/davinci%d", deviceIndex)
					vdevice, err := pkg.DeviceFromPath(path)
					if err != nil {
						return fmt.Errorf("cant get vdevice: %w", err)
					}
					spec.Linux.Devices = append(spec.Linux.Devices, *vdevice)
					spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
						Type:   vdevice.Type,
						Allow:  true,
						Major:  &vdevice.Major,
						Minor:  &vdevice.Minor,
						Access: "rwm",
					})

				}
			}
		}
	}
	return nil
}

func (d *DeviceHandler) DestroyVDevice() error {
	var errors []string
	for _, device := range d.devices {
		dcmiVD := vdeviceToDcmiVdevice(device)
		if err := dcmi.DestroyVDevice(&dcmi.NpuWorker{}, dcmiVD); err != nil {
			errors = append(errors, err.Error())
		}
	}
	if len(errors) > 0 {
		return fmt.Errorf("destory vdevices errors: %s", strings.Join(errors, ", "))
	}
	return nil
}

func (d *DeviceHandler) CleanVDevices(desiredVDevices map[int][]uint32) error {
	for _, device := range d.devices {
		vdevice := vdeviceToDcmiVdevice(device)
		if vdevice.Template != "" {
			existingVDevices, err := d.GetVDeviceIDs(vdeviceToDcmiVdevice(device))
			if err != nil {
				return fmt.Errorf("failed to get vdevices: %w", err)
			}
			toDelVDevices := getVDevicesToDelete(desiredVDevices[int(device.PhyID)], existingVDevices)
			for _, vDevice := range toDelVDevices {
				vdevice.VdeviceID = vDevice
				slog.Info(fmt.Sprintf("has device:%v need to clean", vDevice))
				if err := dcmi.DestroyVDevice(&dcmi.NpuWorker{}, vdevice); err != nil {
					slog.Info(fmt.Sprintf("try to clean vdevice failed: %s, vdevice: %v", err, vdevice))
				}
			}
		}
	}
	return nil
}

func (d *DeviceHandler) GetVDeviceIDs(device dcmi.VDevice) ([]uint32, error) {
	return dcmi.GetVDeviceIDs(&dcmi.NpuWorker{}, device)
}

func vdeviceToDcmiVdevice(device VNpuVDevice) dcmi.VDevice {
	return dcmi.VDevice{
		Template:  device.VDeviceTemplate,
		PhyID:     int32(device.PhyID),
		VdeviceID: uint32(device.VNpuID),
		VgroupID:  uint32(device.VGroupID),
	}
}

func isVDevice(device VNpuVDevice) bool {
	return device.VDeviceTemplate != ""
}

func getVDevicesToDelete(desiredVDevices, existingVDevices []uint32) []uint32 {
	var toDel []uint32
	var exist bool
	for _, id := range existingVDevices {
		exist = false
		for _, v := range desiredVDevices {
			if id == v {
				exist = true
				break
			}
		}
		if !exist {
			toDel = append(toDel, id)
		}
	}
	return toDel
}
