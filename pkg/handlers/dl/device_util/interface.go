//go:build dl
// +build dl

/*
Copyright 2023    Denglin Technology Inc., All rights reserved

THIS SOFTWARE IS DISTRIBUTED "AS IS", WITHOUT EXPRESS OR
IMPLIED WARRANTIES AND CONDITIONS OF ANY KIND
*/
package device_util

import (
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dl/common"
)

//go:generate mockgen -package mock_device_util -destination mock/mock_device_util.go . DeviceUtilsInterface
type DeviceUtilsInterface interface {
	GetDeviceInfoByPath(path string) (*common.DeviceInfo, error)
	GetCapFile(index uint) (string, error)
	GetCapsMajor() (int64, error)
	GetCapsMinorList() ([]int64, error)
}

var api DeviceUtilsInterface

func API() DeviceUtilsInterface {
	return GetDeviceInfoUtils()
}
