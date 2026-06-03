package handlers

import (
	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dcu"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dl"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/enflame"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/iluvatar"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/mlu"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/ppu"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/xpu"
)

type NativeDeviceHandler interface {
	DeviceType() string
	DeviceIDToMounts(spec *specs.Spec, deviceID []string) (devs map[string]string, tools map[string]string)
}

func GetHandlerByType(deviceType string) NativeDeviceHandler {
	switch deviceType {
	case "MLU":
		return mlu.NewMLUDeviceHandler()
	case "DCU":
		return dcu.NewDCUDeviceHandler()
	case "DENGLIN_GPU":
		return dl.NewDLDeviceHandler()
	case "ILUVATAR_GPU":
		return iluvatar.NewIluvatarDeviceHandler()
	case "GCU":
		return enflame.NewEnflameDeviceHandler()
	case "XPU":
		return xpu.NewXPUDeviceHandler()
	case "PPU":
		return ppu.NewPPUDeviceHandler()
	default:
		return nil

	}

}
