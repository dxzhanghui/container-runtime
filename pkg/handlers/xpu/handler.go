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

package xpu

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strings"

	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/common"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/xpu/xpuml"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/utils"
)

type DeviceHandler struct {
	deviceType string
	devInfo    map[string]string
}

func (d *DeviceHandler) DeviceType() string {
	return d.deviceType
}

func (d *DeviceHandler) DeviceIDToMounts(spec *specs.Spec, deviceIDs []string) (map[string]string, map[string]string) {
	slog.Debug(fmt.Sprintf("get xpu deviceIds:%v", deviceIDs))
	if len(deviceIDs) == 1 && deviceIDs[0] == "none" {
		return nil, nil
	}

	if len(deviceIDs) == 1 && deviceIDs[0] == "all" {
		deviceIDs = d.getAllDeviceIDs()
	}

	devices := map[string]string{}
	for _, deviceID := range deviceIDs {
		path := d.devInfo[strings.TrimSpace(deviceID)]
		_, err := os.Stat(path)
		if err != nil {
			slog.Error(fmt.Sprintf("unable to find device path: %s, device uuid: %s", path, deviceID))
			continue
		}
		devices[path] = path
	}
	devices["/dev/xpuctrl"] = "/dev/xpuctrl"
	if _, err := os.Stat("/dev/xdrdrv"); err == nil {
		devices["/dev/xdrdrv"] = "/dev/xdrdrv"
	} else {
		slog.Debug("unable to find /dev/xdrdrv", "err", err)
	}

	mounts := utils.GetToolsMounts([]string{"xpu-smi"})
	conf, err := common.LoadOrionConfig()
	if err != nil {
		slog.Warn(fmt.Sprintf("load config failed with error:%v", err))
	}
	if conf != nil && conf.XpuType == "RG800" {
		if _, err := os.Stat("/usr/local/xpu"); err == nil {
			mounts["/usr/local/xpu"] = "/usr/local/xpu"
		} else {
			slog.Debug("unable to find /usr/local/xpu", "err", err)
		}
		if _, err := os.Stat("/usr/local/xpu/bin/xpu_smi"); err == nil {
			mounts["/usr/local/xpu/bin/xpu_smi"] = "/usr/local/bin/xpu_smi"
		} else {
			slog.Debug("unable to find/usr/local/xpu/bin/xpu-smi", "err", err)
		}
	} else {
		mounts["/usr/local/bin/xpu-smi"] = "/usr/local/bin/xpu-smi"
		mounts["/usr/lib64/libxpuml.so.515.58.kunlun"] = "/usr/lib64/libxpuml.so.515.58.kunlun"
		mounts["/usr/lib64/libxpuml.so.1"] = "/usr/lib64/libxpuml.so.1"
		mounts["/usr/lib64/libxpunvidia-ml.so.515.58.kunlun"] = "/usr/lib64/libxpunvidia-ml.so.515.58.kunlun"
		mounts["/usr/lib64/libxpunvidia-ml.so.1"] = "/usr/lib64/libxpunvidia-ml.so.1"
		mounts["/usr/lib64/libxpucuda.so.515.58.kunlun"] = "/usr/lib64/libxpucuda.so.515.58.kunlun"
		mounts["/usr/lib64/libxpucuda.so.1"] = "/usr/lib64/libxpucuda.so.1"
		mounts["/usr/local/xpu"] = "/usr/local/xpu"
	}
	slog.Debug(fmt.Sprintf("xpu mounts:%v", mounts))
	slog.Debug(fmt.Sprintf("xpu devices:%v", devices))

	return devices, mounts
}

func (d *DeviceHandler) getAllDeviceIDs() []string {
	var ids []string
	for s := range d.devInfo {
		ids = append(ids, s)
	}
	return ids
}

func NewXPUDeviceHandler() *DeviceHandler {
	slog.Debug("enter xpu new handler logic")
	d := &DeviceHandler{
		deviceType: "XPU",
	}
	devs, err := d.getDevices()
	slog.Debug(fmt.Sprintf("xpu get all devices:%v", devs))
	if err != nil {
		slog.Error("unable to get xpu devices", "error", err)
	}

	d.devInfo = devs
	return d
}

func (d *DeviceHandler) getDevices() (map[string]string, error) {
	conf, err := common.LoadOrionConfig()
	if err != nil {
		slog.Warn(fmt.Sprintf("load config failed with error:%v", err))
	}
	slog.Debug("enter xpu get devices logic")

	ret := xpuml.Init()
	if ret != xpuml.SUCCESS {
		return nil, fmt.Errorf("unable to initialize XPUML: %v", xpuml.ErrorString(ret))
	}
	defer func() {
		ret := xpuml.Shutdown()
		if ret != xpuml.SUCCESS {
			slog.Error("unable to shutdown XPUML: %v", xpuml.ErrorString(ret))
		}
	}()

	count, ret := xpuml.DeviceGetCount()
	if ret != xpuml.SUCCESS {
		return nil, fmt.Errorf("unable to get device count: %s", xpuml.ErrorString(ret))
	}

	var devices = make(map[string]string)
	for i := 0; i < count; i++ {
		h, ret := xpuml.DeviceGetHandleByIndex(i)
		if ret != xpuml.SUCCESS {
			return nil, fmt.Errorf("unable to get device at index %d: %v", i, xpuml.ErrorString(ret))
		}

		if conf != nil && conf.XpuType == "RG800" {
			serial, ret := h.GetSerial()
			if ret != xpuml.SUCCESS {
				log.Fatalf("Unable to get serial of device at index %d: %v", i, xpuml.ErrorString(ret))
			}
			slog.Info(fmt.Sprintf("xpu get uuid with serial:%s", serial))
			devices[serial] = fmt.Sprintf("/dev/xpu%d", i)
		} else {
			uuid, ret := h.GetUUID()
			slog.Info(fmt.Sprintf("xpu get uuid with uuid:%s", uuid))
			if ret != xpuml.SUCCESS {
				slog.Error(fmt.Sprintf("unable to get device uuid: %s index: %d", xpuml.ErrorString(ret), i))
				continue
			}
			devices[uuid] = fmt.Sprintf("/dev/xpu%d", i)
		}

	}
	return devices, nil
}
