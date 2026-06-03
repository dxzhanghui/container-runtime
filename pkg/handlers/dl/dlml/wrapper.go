//go:build dl
// +build dl

/*
Copyright 2023    Denglin Technology Inc., All rights reserved

THIS SOFTWARE IS DISTRIBUTED "AS IS", WITHOUT EXPRESS OR
IMPLIED WARRANTIES AND CONDITIONS OF ANY KIND
*/
package dlml

// #include "dlml.h"
import "C"

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unsafe"
)

var formatError = errors.New("Synthetic uuid format error")

type PCIInfo struct {
	BusID string
}

type DeviceWrapper struct {
	dlmlDevice
	// current device info
	UUID        string
	Path        string
	Name        *string
	Memory      *uint64
	CPUAffinity *uint
	PCI         PCIInfo
	// mig device
	Index       *uint
	ParentIndex *uint
	// ParentUUID  string
	ParentPath    string
	Gid           *int
	SyntheticUUID string
}

type DeviceMemory struct {
	Used *uint64
	Free *uint64
}

type DeviceAttributes struct {
	MultiprocessorCount       uint32
	SharedCopyEngineCount     uint32
	SharedDecoderCount        uint32
	SharedEncoderCount        uint32
	SharedJpegCount           uint32
	SharedOfaCount            uint32
	GpuInstanceSliceCount     uint32
	ComputeInstanceSliceCount uint32
	MemorySizeMB              uint64
}

func assert(err error) {
	if err != nil {
		panic(err)
	}
}

func Init() error {
	return dlmlInit()
}

func Shutdown() error {
	return dlmlShutdown()
}

func GetDeviceCount() (uint, error) {
	return dlmlDeviceGetCount()
}

func (d *DeviceWrapper) DeviceMigEnale() (bool, error) {
	return d.dlmlDevice.dlmlDeviceMigEnable()
}

func (d *DeviceWrapper) GetMigDevices() ([]*DeviceWrapper, error) {
	dlmlDevices, err := d.dlmlDevice.dlmlMigDevices()
	if err != nil {
		return nil, err
	}

	var devices []*DeviceWrapper

	for _, dev := range dlmlDevices {
		uuid, err := dev.dlmlDeviceGetUUID()
		if err != nil {
			return nil, err
		}

		name, err := d.dlmlDeviceGetName()
		if err != nil {
			return nil, err
		}

		totalMem, _, err := dev.dlmlDeviceGetMemoryInfo()
		if err != nil {
			return nil, err
		}

		ind, err := dev.dlmlDeviceGetIndex()
		if err != nil {
			return nil, err
		}

		gid, err := dev.DeviceGetGpuInstanceId()
		if err != nil {
			return nil, err
		}

		uuidStr := generateMIGUUID(&d.SyntheticUUID, gid)

		// path := fmt.Sprintf("/dev/denglin-caps/gpu%d-gi%d-ci0", *d.Index, *ind)
		path := fmt.Sprintf("/dev/denglin-caps/gpu%d-gi%d-ci0", *d.Index, *gid)

		device := &DeviceWrapper{
			dlmlDevice:  dev,
			UUID:        *uuid,
			Name:        name,
			Memory:      totalMem,
			CPUAffinity: d.CPUAffinity,

			Path:          path,
			Gid:           gid,
			Index:         ind,
			ParentIndex:   d.Index,
			ParentPath:    d.Path,
			SyntheticUUID: uuidStr,
		}

		devices = append(devices, device)
	}

	return devices, nil
}

func GenerateDevice(index uint) (device *DeviceWrapper, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = r.(error)
		}
	}()

	dlmlDevice, err := dlmlDeviceGetHandleByIndex(index)
	assert(err)

	uuid, err := dlmlDevice.dlmlDeviceGetUUID()
	assert(err)

	uuidStr := generateUUID(uuid)

	minor, err := dlmlDevice.dlmlDeviceGetMinorNumber()
	assert(err)

	busid, err := dlmlDevice.dlmlDeviceGetPciInfo()
	assert(err)

	if minor == nil || busid == nil || uuid == nil {
		return nil, errors.New("unable to obtain device information")
	}
	// path := fmt.Sprintf("/dev/dri/renderD%d", *minor)
	path := fmt.Sprintf("/dev/denglin%d", *minor)
	// node, err := numaNode(*busid)
	// assert(err)

	device = &DeviceWrapper{
		dlmlDevice: dlmlDevice,
		UUID:       *uuid,
		Path:       path,
		// CPUAffinity: node,
		PCI: PCIInfo{
			BusID: *busid,
		},
		Index:         &index,
		SyntheticUUID: uuidStr,
	}

	return device, err
}

func generateUUID(uuid *string) string {
	newUUID := fmt.Sprintf("GPU-%v", *uuid)
	return newUUID
}

func generateMIGUUID(uuid *string, gid *int) string {
	newUUID := fmt.Sprintf("MIG-%v/%d", *uuid, *gid)
	return newUUID
}

func (dt *dlmlDevice) DeviceGetGpuInstanceId() (id *int, err error) {
	var gi C.uint
	r := C.nvmlDeviceGetGpuInstanceId(dt.devicet, &gi)
	gid := int(gi)

	return &gid, dlmlErrorString(r)
}

func (d *DeviceWrapper) DeviceGetGpuInstanceId() (id int, err error) {
	var gi C.uint
	r := C.nvmlDeviceGetGpuInstanceId(d.dlmlDevice.devicet, &gi)

	return int(gi), dlmlErrorString(r)
}

func (d *DeviceWrapper) DeviceGetComputeInstanceId() (id int, err error) {
	var ci C.uint
	r := C.nvmlDeviceGetComputeInstanceId(d.dlmlDevice.devicet, &ci)

	return int(ci), dlmlErrorString(r)
}

func (d *DeviceWrapper) DeviceGetAttributes() (attr DeviceAttributes, err error) {
	var a C.nvmlDeviceAttributes_t
	r := C.nvmlDeviceGetAttributes(d.dlmlDevice.devicet, &a)

	return *(*DeviceAttributes)(unsafe.Pointer(&a)), dlmlErrorString(r)
}

func SplitUUIDString(uuid string) (string, uint, uint, error) {
	migHandle, err := dlmlDeviceGetHandleByUUID(uuid)
	if err == nil {
		// if mig enabled,should not enter this path
		return parseMIGDeviceInfo(migHandle)
	}

	strList := strings.SplitN(uuid, "-", 3)

	if len(strList) != 3 || strList[0] != "MIG" || strList[1] != "GPU" {
		return "", 0, 0, formatError
	}

	strList = strings.SplitN(strList[2], "/", 2)
	if len(strList) != 2 {
		return "", 0, 0, formatError
	}

	gid, err := strconv.Atoi(strList[1])
	if err != nil {
		return "", 0, 0, formatError
	}

	return strList[0], uint(gid), 0, nil
}

func ExtractRealUUID(uuid string) (string, error) {
	gpuRex := "GPU-[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}"
	migRex := "MIG-GPU-[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}/[0-9]+"

	reg := regexp.MustCompile(migRex)
	submate := reg.FindAllString(uuid, -1)

	if len(submate) != 0 {
		if len(submate) == 1 {
			return submate[0], nil
		} else {
			return "", formatError
		}
	}

	reg = regexp.MustCompile(gpuRex)
	submate = reg.FindAllString(uuid, -1)

	if len(submate) == 1 {
		parts := strings.SplitN(submate[0], "-", 2)
		if len(parts) != 2 || parts[0] != "GPU" {
			return "", formatError
		}

		return parts[1], nil
	} else {
		return "", formatError
	}
}

func parseMIGDeviceInfo(migHandle dlmlDevice) (string, uint, uint, error) {
	deviceHandle, err := migHandle.dlmlDeviceGetDeviceHandleFromMigDeviceHandle()
	if err != nil {
		return "", 0, 0, err
	}

	deviceUUID, err := deviceHandle.dlmlDeviceGetUUID()
	if err != nil {
		return "", 0, 0, err
	}

	migDevice := DeviceWrapper{dlmlDevice: migHandle}

	gi, err := migDevice.DeviceGetGpuInstanceId()
	if err != nil {
		return "", 0, 0, err
	}

	ci, err := migDevice.DeviceGetComputeInstanceId()
	if err != nil {
		return "", 0, 0, err
	}

	return *deviceUUID, uint(gi), uint(ci), err
}

////fixme need to chage later
//func ParseMigDeviceUUID(uuid string) (string, uint, uint, error) {
//	migHandle, err := dlmlDeviceGetHandleByUUID(uuid)
//	if err == nil {
//		//if mig enabled,should not enter this path
//		return getMIGDeviceInfo(migHandle)
//	}
//	return parseMigDeviceUUID(uuid)
//}

////fixme need to chage later
//func getMIGDeviceInfo(migHandle dlmlDevice) (string, uint, uint, error) {
//	parentHandle, err := migHandle.dlmlDeviceGetDeviceHandleFromMigDeviceHandle()
//	if err != nil {
//		return "", 0, 0, err
//	}
//
//	parentUUID, err := parentHandle.dlmlDeviceGetUUID()
//	if err != nil {
//		return "", 0, 0, err
//	}
//
//	migDevice := DeviceWrapper{dlmlDevice: migHandle}
//
//	gi, err := migDevice.DeviceGetGpuInstanceId()
//	if err != nil {
//		return "", 0, 0, err
//	}
//
//	ci, err := migDevice.DeviceGetComputeInstanceId()
//	if err != nil {
//		return "", 0, 0, err
//	}
//
//	return *parentUUID, uint(gi), uint(ci), err
//}

////fixme need to chage later , logic error
//func parseMigDeviceUUID(mig string) (string, uint, uint, error) {
//
//	tokens := strings.SplitN(mig, "-", 2)
//	if len(tokens) != 2 || tokens[0] != "MIG" {
//		return "", 0, 0, fmt.Errorf("Unable to parse UUID as MIG device")
//	}
//
//	tokens = strings.SplitN(tokens[1], "/", 3)
//	if len(tokens) != 3 || !strings.HasPrefix(tokens[0], "GPU-") {
//		return "", 0, 0, fmt.Errorf("Unable to parse UUID as MIG device")
//	}
//
//	gi, err := strconv.Atoi(tokens[1])
//	if err != nil {
//		return "", 0, 0, fmt.Errorf("Unable to parse UUID as MIG device")
//	}
//
//	ci, err := strconv.Atoi(tokens[2])
//	if err != nil {
//		return "", 0, 0, fmt.Errorf("Unable to parse UUID as MIG device")
//	}
//
//	return tokens[0], uint(gi), uint(ci), nil
//}

func EventSetCreate() (dlmlEventSet, error) {
	event, err := dlmlEventSetCreate()
	assert(err)

	return *event, err
}

func EventSetFree(e *dlmlEventSet) {
	dlmlEventSetFree(*e)
}
