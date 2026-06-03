package iluvatar

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/NVIDIA/go-nvml/pkg/nvml"
	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg"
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
	if len(deviceIDs) == 1 && deviceIDs[0] == "none" {
		return nil, nil
	}

	if len(deviceIDs) == 1 && deviceIDs[0] == "all" {
		deviceIDs = d.getAllDeviceIDs()
	}

	var index int
	for _, deviceID := range deviceIDs {
		path := d.devInfo[strings.TrimSpace(deviceID)]
		device, err := pkg.DeviceFromPath(path)
		if err != nil {
			slog.Error("cant get device", "error", err)
			continue
		}
		device.Path = fmt.Sprintf("/dev/iluvatar%d", index)
		spec.Linux.Devices = append(spec.Linux.Devices, *device)
		spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
			Type:   device.Type,
			Allow:  true,
			Major:  &device.Major,
			Minor:  &device.Minor,
			Access: "rwm",
		})

		index++
	}

	mounts := map[string]string{}
	corexPaths, err := getCorexPaths()
	if err != nil {
		slog.Error("failed to get corex paths", "error", err)
	}
	for _, path := range corexPaths {
		mounts[path] = path
	}
	tools := utils.GetToolsMounts([]string{"ixsmi"})
	for k, v := range tools {
		mounts[k] = v
	}

	return nil, mounts
}

func (d *DeviceHandler) getAllDeviceIDs() []string {
	var ids []string
	for s := range d.devInfo {
		ids = append(ids, s)
	}
	return ids
}

func NewIluvatarDeviceHandler() *DeviceHandler {
	d := &DeviceHandler{
		deviceType: "ILUVATAR",
	}
	devs, err := d.getDevices()
	if err != nil {
		slog.Error("failed to new DLDeviceHandler", "error", err)
	}
	d.devInfo = devs
	return d
}

func (d *DeviceHandler) getDevices() (map[string]string, error) {
	err := nvml.SetLibraryOptions(nvml.WithLibraryPath("libixml.so"))
	if err != nil {
		return nil, fmt.Errorf("failed to set library: %w", err)
	}

	ret := nvml.Init()
	if ret != nvml.SUCCESS {
		return nil, fmt.Errorf("unable to initialize NVML: %v", nvml.ErrorString(ret))
	}

	defer func() {
		ret := nvml.Shutdown()
		if ret != nvml.SUCCESS {
			slog.Error("unable to shutdown NVML", "error", nvml.ErrorString(ret))
		}
	}()

	count, ret := nvml.DeviceGetCount()
	if ret != nvml.SUCCESS {
		return nil, fmt.Errorf("unable to get device count: %v", nvml.ErrorString(ret))
	}

	var devices = make(map[string]string)
	for i := 0; i < count; i++ {
		device, ret := nvml.DeviceGetHandleByIndex(i)
		if ret != nvml.SUCCESS {
			return nil, fmt.Errorf("unable to get device at index %d: %v", i, nvml.ErrorString(ret))
		}

		uuid, ret := device.GetUUID()
		if ret != nvml.SUCCESS {
			return nil, fmt.Errorf("unable to get uuid of device at index %d: %v", i, nvml.ErrorString(ret))
		}
		devices[uuid] = fmt.Sprintf("/dev/iluvatar%d", i)
	}
	return devices, nil
}

func getCorexPaths() ([]string, error) {
	var paths []string
	entries, err := os.ReadDir("/usr/local")
	if err != nil {
		return nil, fmt.Errorf("failed read sdk paths: %w", err)
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "corex") {
			paths = append(paths, "/usr/local/"+e.Name())
		}
	}
	return paths, nil
}
