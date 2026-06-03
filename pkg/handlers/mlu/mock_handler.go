//go:build !mlu
// +build !mlu

package mlu

import "github.com/opencontainers/runtime-spec/specs-go"

type DeviceHandler struct {
}

func (d DeviceHandler) DeviceType() string {
	return ""
}

func (d DeviceHandler) DeviceIDToMounts(spec *specs.Spec, deviceID []string) (devs map[string]string, tools map[string]string) {
	return map[string]string{}, map[string]string{}
}
func NewMLUDeviceHandler() *DeviceHandler {
	return nil
}
