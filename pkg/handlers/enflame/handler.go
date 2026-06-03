package enflame

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/enflame/efml"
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

	devices := map[string]string{}
	for _, deviceID := range deviceIDs {
		path := d.devInfo[strings.TrimSpace(deviceID)]
		_, err := os.Stat(path)
		if err != nil {
			continue
		}
		devices[path] = path
	}
	devices["/dev/gcuctl"] = "/dev/gcuctl"

	return devices, utils.GetToolsMounts([]string{"enflame-smi", "efsmi"})
}

func (d *DeviceHandler) getAllDeviceIDs() []string {
	var ids []string
	for s := range d.devInfo {
		ids = append(ids, s)
	}
	return ids
}

func NewEnflameDeviceHandler() *DeviceHandler {
	d := &DeviceHandler{
		deviceType: "GCU",
	}
	devs, err := d.getDevices()
	if err != nil {
		slog.Error("failed to new DLDeviceHandler", "error", err)
	}

	d.devInfo = devs
	return d
}

func (d *DeviceHandler) getDevices() (map[string]string, error) {
	if err := efml.InitV2(false); err != nil {
		return nil, fmt.Errorf("unable to initialize EFML: %v", err)
	}

	defer func() {
		if err := efml.Shutdown(); err != nil {
			slog.Error("unable to shutdown EFML", "error", err)
		}
	}()

	count, err := efml.GetDevCount()
	if err != nil {
		return nil, fmt.Errorf("unable to get device count: %w", err)
	}

	var devices = make(map[string]string)
	for i := uint(0); i < count; i++ {
		h, err := efml.GetDeviceHandleByIndex(i)
		if err != nil {
			return nil, fmt.Errorf("unable to get device at index %d: %w", i, err)
		}

		uuid, err := h.GetDevUuid()
		if err != nil {
			slog.Error(fmt.Sprintf("unable to get device uuid: %s index: %d", err, i))
			continue
		}

		devices[uuid] = fmt.Sprintf("/dev/gcu%d", i)
	}
	return devices, nil
}
