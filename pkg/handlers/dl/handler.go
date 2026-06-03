//go:build dl
// +build dl

package dl

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"path"

	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dl/common"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dl/dlml"
)

const (
	DENGLIN_CAPS_DIR = "/dev/denglin-caps"
)

type DeviceHandler struct {
	deviceType string
	devInfo    []*DLDeviceInfo
}

func (d *DeviceHandler) DeviceType() string {
	return d.deviceType
}

func (d *DeviceHandler) DeviceIDToMounts(spec *specs.Spec, deviceIDs []string) (map[string]string, map[string]string) {
	if len(deviceIDs) == 1 && deviceIDs[0] == "none" {
		return nil, nil
	}

	parseList := make([]ParserInterface, 0)

	parseList = append(parseList, &CommonDeviceParser{})

	if len(deviceIDs) == 1 && deviceIDs[0] == "all" {
		parseList = append(parseList, &AllDeviceParser{})
	} else {
		parseList = append(parseList, &MigDeviceParser{})
		parseList = append(parseList, &DeviceParser{})
	}

	rewriterList := make([]RewriterInterface, 0)

	// add mod probe rewriter
	probeHostPath, err := exec.LookPath(common.ModProbeContainer)
	if err != nil {
		slog.Error(fmt.Sprintf("find %s fail, err: %s", common.ModProbeContainer, err))
		data := []byte("#!/bin/bash")
		if err := os.WriteFile("/usr/bin/"+common.ModProbeContainer, data, 0777); err != nil {
			slog.Error(fmt.Sprintf("failed to create %s file, err : %s", common.ModProbeContainer, err))
			return nil, nil
		}
		probeHostPath = "/usr/bin/" + common.ModProbeContainer
	}

	modProbeContainerPath := path.Join(common.RunPath, common.ModProbe)
	rewriterList = append(rewriterList, NewBindRewriter(probeHostPath, modProbeContainerPath))

	sdkRewriter, err := NewSDKFileRewriter(common.SdkConfigFile)
	if err != nil {
		slog.Error("get sdk rewriters fail", "error", err)
		return nil, nil
	}
	rewriterList = append(rewriterList, sdkRewriter)

	rewriterList = append(rewriterList, NewProcFileRewriter(d.devInfo))

	var deviceSet = make(map[string]struct{})
	for _, deviceID := range deviceIDs {
		deviceSet[deviceID] = struct{}{}
	}

	for _, parserOne := range parseList {
		deviceList, err := parserOne.Parse(deviceSet, d.devInfo)
		if err != nil {
			slog.Error("parse fail", "error", err)
			return nil, nil
		}

		for _, device := range deviceList {
			rewriter, err := NewDeviceRewriter(device)
			if err != nil {
				slog.Error(fmt.Sprintf("new device rewriter fail, device info: %+v, err: %s", *device, err))
				return nil, nil
			}

			rewriterList = append(rewriterList, rewriter)
		}
	}

	if len(deviceIDs) == 1 && deviceIDs[0] == "all" {
		rewriterList = append(rewriterList, NewBindRewriter(DENGLIN_CAPS_DIR, DENGLIN_CAPS_DIR))
	}

	for _, rewriter := range rewriterList {
		spec, err = rewriter.Rewrite(spec)
		if err != nil {
			slog.Error(fmt.Sprintf("%+v rewrite fail: %s", rewriter.GetType(), err))
			return nil, nil
		}
	}

	return nil, nil
}

func NewDLDeviceHandler() *DeviceHandler {
	d := &DeviceHandler{
		deviceType: "DL",
	}
	devs, err := d.getDevices()
	if err != nil {
		slog.Error("failed to new DLDeviceHandler", "error", err)
	}
	d.devInfo = devs
	return d
}

type DLSubDeviceInfo struct {
	Index         uint
	ParentIndex   uint
	Path          string
	ParentPath    string
	SyntheticUUID string
	MIGEnabled    bool
}

type DLDeviceInfo struct {
	DLSubDeviceInfo
	MigDeviceInfo []*DLDeviceInfo
}

func (d *DeviceHandler) getDevices() ([]*DLDeviceInfo, error) {
	err := dlml.Init()
	if err != nil {
		return nil, fmt.Errorf("failed to init dlml: %w", err)
	}

	defer func() {
		err := dlml.Shutdown()
		if err != nil {
			slog.Error("failed to shutdown dlml", "error", err)
		}
	}()

	n, err := dlml.GetDeviceCount()
	if err != nil {
		return nil, fmt.Errorf("dlml: failed to get device count: %w", err)
	}

	var allDevices []*DLDeviceInfo

	for i := uint(0); i < n; i++ {
		d, err := dlml.GenerateDevice(i)
		if err != nil {
			return nil, fmt.Errorf("dlml: failed to generate device: %w", err)
		}

		migEnabled, err := d.DeviceMigEnale()
		if err != nil {
			return nil, fmt.Errorf("dlml: failed to get migEnabled: %w", err)
		}

		deviceInfo := getDeviceInfo(d)

		if !migEnabled {
			allDevices = append(allDevices, deviceInfo)

			continue
		}

		deviceInfo.MIGEnabled = true

		devs, err := d.GetMigDevices()
		if err != nil {
			return nil, fmt.Errorf("dlml: failed to get mig devices: %w", err)
		}

		for _, dev := range devs {
			deviceInfo.MigDeviceInfo = append(deviceInfo.MigDeviceInfo, getDeviceInfo(dev))
		}

		allDevices = append(allDevices, deviceInfo)
	}

	return allDevices, nil
}

func getDeviceInfo(d *dlml.DeviceWrapper) *DLDeviceInfo {
	deviceInfo := &DLDeviceInfo{
		DLSubDeviceInfo: DLSubDeviceInfo{
			Path:          d.Path,
			ParentPath:    d.ParentPath,
			SyntheticUUID: d.SyntheticUUID,
		},
	}

	if d.Index != nil {
		deviceInfo.Index = *d.Index
	}

	if d.ParentIndex != nil {
		deviceInfo.ParentIndex = *d.ParentIndex
	}

	return deviceInfo
}
