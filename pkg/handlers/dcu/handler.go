package dcu

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/NVIDIA/orion-container-runtime/pkg/common"
	"github.com/opencontainers/runtime-spec/specs-go"
)

type DeviceHandler struct {
	deviceType string
	devInfo    map[string][]string
}

func (d *DeviceHandler) DeviceType() string {
	return d.deviceType
}

func (d *DeviceHandler) getAllDeviceIDs() []string {
	var allDevs []string
	for id := range d.devInfo {
		allDevs = append(allDevs, id)
	}
	return allDevs
}
func (d *DeviceHandler) DeviceIDToMounts(spec *specs.Spec, deviceIDs []string) (map[string]string, map[string]string) {
	slog.Debug(fmt.Sprintf("dcu: get deviceIds:%v", deviceIDs))
	if len(deviceIDs) == 1 && deviceIDs[0] == "all" {
		deviceIDs = d.getAllDeviceIDs()
	}
	if len(deviceIDs) == 1 && deviceIDs[0] == "none" {
		return nil, nil
	}

	devices := map[string]string{}
	mounts := map[string]string{}
	for _, deviceID := range deviceIDs {
		slog.Debug(fmt.Sprintf("dcu: deviceId:%s", deviceID))
		paths := d.devInfo[strings.TrimSpace(deviceID)]
		for _, path := range paths {
			_, err := os.Stat(path)
			if err != nil {
				slog.Warn(fmt.Sprintf("dcu: stat:%s error:%v", path, err))
				continue
			}
			devices[path] = path
		}
	}

	kfdDev := "/dev/kfd"
	if fileExists(kfdDev) {
		devices[kfdDev] = kfdDev
	}

	mkfdDev := "/dev/mkfd"
	if fileExists(mkfdDev) {
		devices[mkfdDev] = mkfdDev
	}

	hyhalMnt := "/opt/hyhal"
	if fileExists(hyhalMnt) {
		mounts[hyhalMnt] = hyhalMnt
	}

	return devices, mounts
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func NewDCUDeviceHandler() *DeviceHandler {
	devs := getDevices()
	slog.Debug(fmt.Sprintf("dcu: getDevices:%v", devs))
	return &DeviceHandler{
		deviceType: "DCU",
		devInfo:    devs,
	}
}

// [TF2Axxxx]["/dev/dri/card0","/dev/dri/renderD128"]
func getDevices() map[string][]string {
	devices := map[string][]string{}
	orionConfig, err := common.LoadOrionConfig()
	if err != nil {
		slog.Error(fmt.Sprintf("dcu load orion config failed with error:%v", err))
		return devices
	}
	dcuMName := ""
	if orionConfig.OrionDcuDeiverPathName != "" {
		dcuMName = orionConfig.OrionDcuDeiverPathName
	} else {
		if _, err := os.Stat("/sys/module/hydcu/drivers/"); err != nil {
			if _, err := os.Stat("/sys/module/hycu/drivers/"); err != nil {
				slog.Warn(fmt.Sprintf("stat dydcu & dycu failed with error:%v", err))
				return devices
			} else {
				dcuMName = "hycu"
			}
		} else {
			dcuMName = "hydcu"
		}
	}

	driverPath := fmt.Sprintf("/sys/module/%s/drivers/", dcuMName)
	globPath := fmt.Sprintf("/sys/module/%s/drivers/pci:%s/[0-9a-fA-F][0-9a-fA-F][0-9a-fA-F][0-9a-fA-F]:*", dcuMName, dcuMName)

	slog.Debug(fmt.Sprintf("dcu: get driver path::%s", driverPath))
	slog.Debug(fmt.Sprintf("dcu: globPath:%s", globPath))

	//ex: /sys/module/amdgpu/drivers/pci:amdgpu/0000:19:00.0
	matches, _ := filepath.Glob(globPath)

	for _, path := range matches {
		devPaths, _ := filepath.Glob(path + "/drm/*")
		var cardName string
		for _, devPath := range devPaths {
			name := filepath.Base(devPath)
			if name[0:4] == "card" {
				cardName = name
			}
		}
		serial := strings.TrimSpace(getSerialNumber(cardName))
		if serial == "" {
			continue
		}
		devices[serial] = []string{
			fmt.Sprintf("/dev/dri/%s", cardName),
		}
		for _, devPath := range devPaths {
			switch name := filepath.Base(devPath); {
			case name[0:4] == "card":
			case name[0:7] == "renderD":
				devices[serial] = append(devices[serial], fmt.Sprintf("/dev/dri/%s", name))
			}
		}
	}
	return devices
}
func getSerialNumber(cardName string) string {
	serialPath := fmt.Sprintf("/sys/class/drm/%s/device/serial_number", cardName)
	_, err := os.Stat(serialPath)
	if err != nil {
		return ""
	}
	serial, err := os.ReadFile(serialPath)
	if err != nil {
		return ""
	}
	slog.Debug(fmt.Sprintf("dcu: get serial number:%s", string(serial)))
	return string(serial)
}
