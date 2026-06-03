//go:build mlu
// +build mlu

package mlu

import (
	"fmt"
	"log"
	"log/slog"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/mlu/cndev"
)

const (
	mluDeviceName            = "/dev/cambricon_dev"
	mluMonitorDeviceName     = "/dev/cambricon_ctl"
	mluMsgqDeviceName        = "/dev/cambr-msgq"
	mluRPCDeviceName         = "/dev/cambr-rpc"
	mluCmsgDeviceName        = "/dev/cmsg_ctrl"
	mluIpcmDeviceName        = "/dev/cambricon_ipcm"
	mluCommuDeviceName       = "/dev/commu"
	mluUARTConsoleDeviceName = "/dev/ttyMS"
	mluRPMsgDir              = "/dev/cambricon/"
	mluSplitDeviceName       = "/dev/cambricon-split"
)

var tools = []string{"cnmon"}

type DeviceHandler struct {
	deviceType        string
	devsInfo          map[string]*cndev.Device
	hasCtrlDev        bool
	hasMsgqDev        bool
	hasRPCDev         bool
	hasCmsgDev        bool
	hasIpcmDev        bool
	hasCommuDev       bool
	hasUARTConsoleDev bool
	hasSplitDev       bool
}

func hostDeviceExistsWithPrefix(prefix string) bool {
	matches, err := filepath.Glob(prefix + "*")
	if err != nil {
		return false
	}
	return len(matches) > 0
}

func NewMLUDeviceHandler() *DeviceHandler {
	err := cndev.Init()
	if err != nil {
		log.Panicln("failed to initialize mlu driver,err", err)
	}
	devs, err := getDevices()
	if err != nil {
		return nil
	}
	return &DeviceHandler{
		deviceType:        "MLU",
		devsInfo:          devs,
		hasCtrlDev:        hostDeviceExistsWithPrefix(mluMonitorDeviceName),
		hasMsgqDev:        hostDeviceExistsWithPrefix(mluMsgqDeviceName),
		hasRPCDev:         hostDeviceExistsWithPrefix(mluRPCDeviceName),
		hasCmsgDev:        hostDeviceExistsWithPrefix(mluCmsgDeviceName),
		hasCommuDev:       hostDeviceExistsWithPrefix(mluCommuDeviceName),
		hasIpcmDev:        hostDeviceExistsWithPrefix(mluIpcmDeviceName),
		hasUARTConsoleDev: hostDeviceExistsWithPrefix(mluUARTConsoleDeviceName),
		hasSplitDev:       hostDeviceExistsWithPrefix(mluSplitDeviceName),
	}
}

func (m *DeviceHandler) DeviceType() string {
	return m.deviceType
}

func (m *DeviceHandler) getAllDeviceIDs() []string {
	deviceIDs := []string{}
	// the format here，is MLU-<deviceID>
	for id := range m.devsInfo {
		idArr := strings.Split(id, "-")
		deviceIDs = append(deviceIDs, strings.Join(idArr[1:], "-"))
	}
	return deviceIDs
}
func (m *DeviceHandler) DeviceIDToMounts(spec *specs.Spec, deviceID []string) (map[string]string, map[string]string) {
	if len(deviceID) == 1 && deviceID[0] == "all" {
		deviceID = m.getAllDeviceIDs()
	}
	if len(deviceID) == 1 && deviceID[0] == "none" {
		return nil, nil
	}
	paths := m.uuidToPath(deviceID)
	mounts := make(map[string]string)
	for id, devpath := range paths {
		var index int
		_, err := fmt.Sscanf(devpath, mluDeviceName+"%d", &index)
		if err != nil {
			continue
		}
		if m.hasMsgqDev {
			mounts[fmt.Sprintf(mluMsgqDeviceName+":%d", index)] = fmt.Sprintf(mluMsgqDeviceName+":%d", id)
		}
		if m.hasRPCDev {
			mounts[fmt.Sprintf(mluRPCDeviceName+":%d", index)] = fmt.Sprintf(mluRPCDeviceName+":%d", id)
		}
		if m.hasCmsgDev {
			mounts[fmt.Sprintf(mluCmsgDeviceName+"%d", index)] = fmt.Sprintf(mluCmsgDeviceName+"%d", id)
		}
		if m.hasCommuDev {
			mounts[fmt.Sprintf(mluCommuDeviceName+"%d", index)] = fmt.Sprintf(mluCommuDeviceName+"%d", id)
		}
		if m.hasIpcmDev {
			mounts[fmt.Sprintf(mluIpcmDeviceName+"%d", index)] = fmt.Sprintf(mluIpcmDeviceName+"%d", id)
		}
		if m.hasCtrlDev {
			mounts[mluMonitorDeviceName] = mluMonitorDeviceName
		}
		mounts[devpath] = mluDeviceName + strconv.Itoa(id)
	}
	toolMap := map[string]string{}
	for _, tool := range tools {
		toolPath, err := exec.LookPath(tool)
		if err != nil {
			slog.Error(fmt.Sprintf("failed to lookup %s,ensure this tool is installed", tool))
		}
		toolMap[toolPath] = toolPath
	}

	return mounts, toolMap
}

func getDevices() (map[string]*cndev.Device, error) {
	devsInfo := map[string]*cndev.Device{}

	num, err := cndev.GetDeviceCount()
	if err != nil {
		return nil, err
	}
	for i := uint(0); i < num; i++ {
		d, err := cndev.NewDeviceLite(i, false)
		if err != nil {
			return nil, err
		}
		devsInfo[d.UUID] = d
	}
	return devsInfo, nil
}
func (m *DeviceHandler) uuidToPath(uuids []string) []string {
	var paths []string
	for _, uuid := range uuids {
		if dev, ok := m.devsInfo["MLU-"+uuid]; ok {
			paths = append(paths, dev.Path)
		}
	}
	return paths
}
