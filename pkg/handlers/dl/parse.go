//go:build dl
// +build dl

/*
Copyright 2024 BaiLian.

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
package dl

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/sirupsen/logrus"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dl/common"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dl/device_util"
)

type ParserInterface interface {
	Parse(deviceSet map[string]struct{}, dlDeviceList []*DLDeviceInfo) ([]*common.DeviceInfo, error)
}

type AllDeviceParser struct{}

func (p *AllDeviceParser) Parse(deviceSet map[string]struct{}, dlDeviceList []*DLDeviceInfo) ([]*common.DeviceInfo, error) {
	DeviceInfoList := make([]*common.DeviceInfo, 0)

	// denglin devices
	devicePathList := make([]string, 0)

	for i := 0; i < len(dlDeviceList); i++ {
		denglinDevStr := fmt.Sprintf("/dev/denglin%d", i)
		jpgPath := denglinDevStr + "-jpeg"
		vidPath := denglinDevStr + "-vid"
		devicePathList = append(devicePathList, denglinDevStr)
		devicePathList = append(devicePathList, jpgPath)
		devicePathList = append(devicePathList, vidPath)
	}

	for _, devicePath := range devicePathList {
		deviceInfo, err := device_util.API().GetDeviceInfoByPath(devicePath)
		if err != nil {
			return nil, fmt.Errorf("all parser fail, invalid device path: %s, err: %w", devicePath, err)
		}

		deviceInfo.MountDevice = true
		deviceInfo.EnableCgroup = true

		DeviceInfoList = append(DeviceInfoList, deviceInfo)
	}

	// denglin caps
	capsMajor, err := device_util.API().GetCapsMajor()
	if err != nil {
		return nil, fmt.Errorf("all parser fail: %w", err)
	}

	capsMinorList, err := device_util.API().GetCapsMinorList()
	if err != nil {
		return nil, fmt.Errorf("all parser fail: %w", err)
	}

	for _, capsMinor := range capsMinorList {
		DeviceInfoList = append(DeviceInfoList, &common.DeviceInfo{
			Major:        capsMajor,
			Minor:        capsMinor,
			MountDevice:  false,
			EnableCgroup: true,
		})
	}

	return DeviceInfoList, nil
}

type MigDeviceParser struct{}

var migPatternList = []string{
	"^MIG-GPU-[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}",
	"^[0-9]+:[0-9]+$",
}

func (p *MigDeviceParser) Parse(deviceSet map[string]struct{}, dlDeviceList []*DLDeviceInfo) ([]*common.DeviceInfo, error) {
	// filter mig devices
	filterDeviceSet, err := filterDevices(deviceSet, migPatternList)
	if err != nil {
		return nil, fmt.Errorf("mig parser fail: %w", err)
	}

	// get device path
	devicePathSet := make(map[string]struct{})

	for _, dlDeviceNormal := range dlDeviceList {
		for _, dlDevice := range dlDeviceNormal.MigDeviceInfo {
			// normal devices
			if dlDevice.ParentPath == "" {
				continue
			}

			syntheticIndex := fmt.Sprintf("%v:%v", dlDevice.ParentIndex, dlDevice.Index)
			_, matchIndex := filterDeviceSet[syntheticIndex]

			if matchIndex {
				logrus.Infof("mig parser match index: %v", dlDevice.Index)

				delete(filterDeviceSet, syntheticIndex)
			}

			_, matchUUID := filterDeviceSet[dlDevice.SyntheticUUID]
			if matchUUID {
				delete(filterDeviceSet, dlDevice.SyntheticUUID)
			}

			if matchIndex || matchUUID {
				devicePathSet[dlDevice.Path] = struct{}{}
				devicePathSet[dlDevice.ParentPath] = struct{}{}

				jpgPath := dlDevice.ParentPath + "-jpeg"
				vidPath := dlDevice.ParentPath + "-vid"
				devicePathSet[jpgPath] = struct{}{}
				devicePathSet[vidPath] = struct{}{}
			}
		}
	}

	// get device info
	DeviceInfoList := make([]*common.DeviceInfo, 0, len(devicePathSet))

	for devicePath := range devicePathSet {
		deviceInfo, err := device_util.API().GetDeviceInfoByPath(devicePath)
		if err != nil {
			return nil, fmt.Errorf("device parser fail, invalid device path: %s, err: %w", devicePath, err)
		}

		deviceInfo.MountDevice = true
		deviceInfo.EnableCgroup = true

		DeviceInfoList = append(DeviceInfoList, deviceInfo)
	}

	return DeviceInfoList, nil
}

func filterDevices(deviceSet map[string]struct{}, patternList []string) (map[string]struct{}, error) {
	regList := make([]*regexp.Regexp, 0, len(patternList))

	for _, pattern := range patternList {
		regList = append(regList, regexp.MustCompile(pattern))
	}

	filterDeviceSet := make(map[string]struct{})

	for device := range deviceSet {
		for _, reg := range regList {
			submate := reg.FindAllString(device, -1)
			if length := len(submate); length > 0 {
				if length == 1 {
					filterDeviceSet[device] = struct{}{}
				} else {
					return nil, fmt.Errorf("the string format is inconsistent with regexp: %s, string: %s, invalid device", reg.String(), device)
				}

				break
			}
		}
	}

	return filterDeviceSet, nil
}

type DeviceParser struct{}

var patternList = []string{
	"^GPU-[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}",
	"^[0-9]+$",
}

func (p *DeviceParser) Parse(deviceSet map[string]struct{}, dlDeviceList []*DLDeviceInfo) ([]*common.DeviceInfo, error) {
	// filter normal devices
	filterDeviceSet, err := filterDevices(deviceSet, patternList)
	if err != nil {
		return nil, fmt.Errorf("device parser fail: %w", err)
	}

	// get device path
	devicePathSet := make(map[string]struct{})

	for _, dlDevice := range dlDeviceList {
		index := strconv.FormatUint(uint64(dlDevice.Index), 10)
		_, matchIndex := filterDeviceSet[index]

		if matchIndex {
			if dlDevice.MIGEnabled {
				return nil, fmt.Errorf("device parser match index: %v, match raw device, but the device enabled mig", dlDevice.Index)
			}
			delete(filterDeviceSet, index)
		}

		_, matchUUID := filterDeviceSet[dlDevice.SyntheticUUID]
		if matchUUID {
			if dlDevice.MIGEnabled {
				return nil, fmt.Errorf("device parser match UUID: %v, match raw device, but the device enabled mig", dlDevice.SyntheticUUID)
			}
			delete(filterDeviceSet, dlDevice.SyntheticUUID)
		}

		if matchIndex || matchUUID {
			devicePathSet[dlDevice.Path] = struct{}{}

			jpgPath := dlDevice.Path + "-jpeg"
			vidPath := dlDevice.Path + "-vid"
			devicePathSet[jpgPath] = struct{}{}
			devicePathSet[vidPath] = struct{}{}

			// caps
			devStr, err := device_util.API().GetCapFile(dlDevice.Index)
			if err != nil {
				return nil, fmt.Errorf("get cap file fail, index: %v, err: %w", dlDevice.Index, err)
			}

			devicePathSet[devStr] = struct{}{}
		}
	}

	// get device info
	DeviceInfoList := make([]*common.DeviceInfo, 0, len(devicePathSet))

	for devicePath := range devicePathSet {
		deviceInfo, err := device_util.API().GetDeviceInfoByPath(devicePath)
		if err != nil {
			return nil, fmt.Errorf("device parser fail, invalid device path: %s, err: %w", devicePath, err)
		}

		deviceInfo.MountDevice = true
		deviceInfo.EnableCgroup = true
		DeviceInfoList = append(DeviceInfoList, deviceInfo)
	}

	return DeviceInfoList, nil
}

var commonDevices = []string{
	"/dev/denglin-caps/mig-monitor",
	"/dev/denglin-ctrl",
	"/dev/denglin-uvm",
}

type CommonDeviceParser struct{}

func (p *CommonDeviceParser) Parse(deviceSet map[string]struct{}, dlDeviceList []*DLDeviceInfo) ([]*common.DeviceInfo, error) {
	DeviceInfoList := make([]*common.DeviceInfo, 0, len(commonDevices))

	for _, devicePath := range commonDevices {
		deviceInfo, err := device_util.API().GetDeviceInfoByPath(devicePath)
		if err != nil {
			return nil, fmt.Errorf("common parser fail, invalid device path: %s, err: %w", devicePath, err)
		}

		deviceInfo.MountDevice = true
		deviceInfo.EnableCgroup = true

		logrus.Infof("common parser add device: %v", devicePath)

		DeviceInfoList = append(DeviceInfoList, deviceInfo)
	}

	return DeviceInfoList, nil
}
