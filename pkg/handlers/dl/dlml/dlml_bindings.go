//go:build dl
// +build dl

/*
Copyright 2023    Denglin Technology Inc., All rights reserved

THIS SOFTWARE IS DISTRIBUTED "AS IS", WITHOUT EXPRESS OR
IMPLIED WARRANTIES AND CONDITIONS OF ANY KIND
*/
package dlml

/*
#cgo CFLAGS: -I./
#cgo linux LDFLAGS: -ldlml -Wl,--unresolved-symbols=ignore-in-object-files -L/${SRCDIR}
#include "dlml.h"
*/
import "C"

import (
	"fmt"
)

const (
	NAME_BUFFER_SIZE          = C.NVML_DEVICE_NAME_BUFFER_SIZE
	UUID_BUFFER_SIZE          = C.NVML_DEVICE_UUID_V2_BUFFER_SIZE
	EventTypeXidCriticalError = C.nvmlEventTypeXidCriticalError
)

type (
	dlmlDevice   struct{ devicet C.nvmlDevice_t }
	dlmlEventSet struct{ eventSett C.nvmlEventSet_t }
	Event        struct {
		UUID              *string
		GpuInstanceId     *uint
		ComputeInstanceId *uint
		Etype             uint64
		Edata             uint64
	}
)

func dlmlErrorString(r C.nvmlReturn_t) error {
	if r == C.NVML_SUCCESS {
		return nil
	}

	err := C.GoString(C.nvmlErrorString(r))

	return fmt.Errorf("nvmlReturn_t goString: %v", err)
}

func dlmlInit() error {
	r := C.nvmlInit()
	return dlmlErrorString(r)
}

func dlmlShutdown() error {
	r := C.nvmlShutdown()
	return dlmlErrorString(r)
}

func dlmlDeviceGetCount() (uint, error) {
	var deviceCount C.uint

	r := C.nvmlDeviceGetCount(&deviceCount)

	return uint(deviceCount), dlmlErrorString(r)
}

func dlmlDeviceGetHandleByIndex(idx uint) (dlmlDevice, error) {
	var device C.nvmlDevice_t

	r := C.nvmlDeviceGetHandleByIndex(C.uint(idx), &device)
	dt := dlmlDevice{device}

	return dt, dlmlErrorString(r)
}

func dlmlDeviceGetHandleByUUID(uuid string) (dlmlDevice, error) {
	var device C.nvmlDevice_t

	r := C.nvmlDeviceGetHandleByUUID(C.CString(uuid), &device)

	return dlmlDevice{device}, dlmlErrorString(r)
}

func (dt dlmlDevice) dlmlDeviceGetName() (*string, error) {
	var name [NAME_BUFFER_SIZE]C.char

	r := C.nvmlDeviceGetName(dt.devicet, &name[0], NAME_BUFFER_SIZE)
	if r == C.NVML_ERROR_NOT_SUPPORTED {
		return nil, nil
	}

	return getStringPtr(&name[0]), dlmlErrorString(r)
}

func (dt dlmlDevice) dlmlDeviceGetIndex() (*uint, error) {
	var index C.uint
	r := C.nvmlDeviceGetIndex(dt.devicet, &index)

	if err := dlmlErrorString(r); err != nil {
		return nil, err
	}

	return getUintPtr(index), nil
}

func (dt dlmlDevice) dlmlDeviceGetUUID() (*string, error) {
	var uuid [UUID_BUFFER_SIZE]C.char

	r := C.nvmlDeviceGetUUID(dt.devicet, &uuid[0], UUID_BUFFER_SIZE)
	if r == C.NVML_ERROR_NOT_SUPPORTED {
		return nil, nil
	}

	return getStringPtr(&uuid[0]), dlmlErrorString(r)
}

func (dt dlmlDevice) dlmlDeviceGetPciInfo() (*string, error) {
	var pci C.nvmlPciInfo_t

	r := C.nvmlDeviceGetPciInfo(dt.devicet, &pci)
	if r == C.NVML_ERROR_NOT_SUPPORTED {
		return nil, nil
	}

	return getStringPtr(&pci.busId[0]), dlmlErrorString(r)
}

func (dt dlmlDevice) dlmlDeviceGetMinorNumber() (*uint, error) {
	var minor C.uint

	r := C.nvmlDeviceGetMinorNumber(dt.devicet, &minor)
	if r == C.NVML_ERROR_NOT_SUPPORTED {
		return nil, nil
	}

	return getUintPtr(minor), dlmlErrorString(r)
}

func (dt dlmlDevice) dlmlDeviceGetMemoryInfo() (totalMem *uint64, devMem DeviceMemory, err error) {
	var mem C.nvmlMemory_t

	r := C.nvmlDeviceGetMemoryInfo(dt.devicet, &mem)
	if r == C.NVML_ERROR_NOT_SUPPORTED {
		return
	}

	err = dlmlErrorString(r)

	if r != C.NVML_SUCCESS {
		return
	}

	totalMem = getUint64Ptr(mem.total)
	if totalMem != nil {
		*totalMem /= 1024 * 1024
	}

	usedMem := getUint64Ptr(mem.used)
	if usedMem != nil {
		*usedMem /= 1024 * 1024
	}

	freeMem := getUint64Ptr(mem.free)
	if freeMem != nil {
		*freeMem /= 1024 * 1024
	}

	devMem = DeviceMemory{
		Used: usedMem,
		Free: freeMem,
	}

	return
}

func (dt *dlmlDevice) dlmlDeviceGetMigMode() (*uint, error) {
	var currentMode, pendingMode C.uint

	r := C.nvmlDeviceGetMigMode(dt.devicet, &currentMode, &pendingMode)
	if r == C.NVML_ERROR_NOT_SUPPORTED {
		return getUintPtr(currentMode), nil
	}

	return getUintPtr(currentMode), dlmlErrorString(r)
}

func (dt *dlmlDevice) dlmlDeviceMigEnable() (bool, error) {
	currentMode, _ := dt.dlmlDeviceGetMigMode()
	return (C.uint(*currentMode) == C.NVML_DEVICE_MIG_ENABLE), nil
}

func (dt *dlmlDevice) dlmlDeviceGetMaxMigDeviceCount() (*uint, error) {
	var count C.uint
	r := C.nvmlDeviceGetMaxMigDeviceCount(dt.devicet, &count)

	return getUintPtr(count), dlmlErrorString(r)
}

func (dt *dlmlDevice) dlmlMigDevices() ([]dlmlDevice, error) {
	countPtr, err := dt.dlmlDeviceGetMaxMigDeviceCount()
	count := int(*countPtr)

	if err != nil {
		return nil, err
	}

	var device_tArray []dlmlDevice

	for i := 0; i < count; i++ {
		var mig C.nvmlDevice_t

		r := C.nvmlDeviceGetMigDeviceHandleByIndex(dt.devicet, C.uint(i), &mig)
		if r == C.NVML_ERROR_NOT_FOUND {
			// log.Println("DLML_ERROR_NOT_FOUND, index:", i)
			continue
		}

		if err := dlmlErrorString(r); err != nil {
			return nil, err
		}

		device_tArray = append(device_tArray, dlmlDevice{mig})
	}

	return device_tArray, nil
}

func (dt *dlmlDevice) dlmlDeviceGetDeviceHandleFromMigDeviceHandle() (dlmlDevice, error) {
	var parentDevice C.nvmlDevice_t
	r := C.nvmlDeviceGetDeviceHandleFromMigDeviceHandle(dt.devicet, &parentDevice)

	if err := dlmlErrorString(r); err != nil {
		return dlmlDevice{}, err
	}

	return dlmlDevice{parentDevice}, nil
}

func dlmlEventSetCreate() (*dlmlEventSet, error) {
	var evenSet C.nvmlEventSet_t
	r := C.nvmlEventSetCreate(&evenSet)

	return &dlmlEventSet{evenSet}, dlmlErrorString(r)
}

func dlmlEventSetFree(e dlmlEventSet) {
	C.nvmlEventSetFree(e.eventSett)
}

// fixme need to chage later
func RegisterEvent(e dlmlEventSet, eventTypes int) error {
	c, err := dlmlDeviceGetCount()
	if err != nil {
		return err
	}

	var i uint
	for i = 0; i < c; i++ {
		dt, err := dlmlDeviceGetHandleByIndex(i)
		if err != nil {
			return err
		}

		r := C.nvmlDeviceRegisterEvents(dt.devicet, C.ulonglong(eventTypes), e.eventSett)

		if err = dlmlErrorString(r); err != nil {
			return err
		}
	}

	return nil
}

func dlmlDeviceRegisterEvents(dt *C.nvmlDevice_t, e *dlmlEventSet, eventTypes *int) error {
	r := C.nvmlDeviceRegisterEvents(*dt, C.ulonglong(*eventTypes), (*e).eventSett)
	return dlmlErrorString(r)
}

func DeviceRegisterEvents(e dlmlEventSet, eventTypes int, target string) error {
	c, err := dlmlDeviceGetCount()
	if err != nil {
		return err
	}

	var i uint
	for i = 0; i < c; i++ {
		d, err := dlmlDeviceGetHandleByIndex(i)
		if err != nil {
			return err
		}

		uuid, err := d.dlmlDeviceGetUUID()
		if err != nil {
			return err
		}

		if *uuid != target {
			continue
		}

		r := dlmlDeviceRegisterEvents(&d.devicet, &e, &eventTypes)
		if r != nil {
			return r
		}

		return nil
	}

	return fmt.Errorf("No corresponding device found")
}

// fixme need to chage later
func EventSetWait(e dlmlEventSet, timeout uint) (Event, error) {
	var data C.nvmlEventData_t

	r := C.nvmlEventSetWait(e.eventSett, &data, C.uint(timeout))
	data.gpuInstanceId = 0xFFFFFFFF
	data.computeInstanceId = 0xFFFFFFFF

	if err := dlmlErrorString(r); err != nil {
		return Event{}, err
	}

	uuid, _ := dlmlDevice{data.device}.dlmlDeviceGetUUID()

	return Event{
		UUID:              uuid,
		Etype:             uint64(data.eventType),
		Edata:             uint64(data.eventData),
		GpuInstanceId:     getUintPtr(data.gpuInstanceId),
		ComputeInstanceId: getUintPtr(data.computeInstanceId),
	}, nil
}

////fixme need to chage later
//func RegisterEventForDevice(e dlmlEventSet, eventTypes int, uuid string) error {
//	c, err := dlmlDeviceGetCount()
//	if err != nil {
//		return err
//	}
//
//	var i uint
//	for i = 0; i < c; i++ {
//		d, err := dlmlDeviceGetHandleByIndex(i)
//		if err != nil {
//			return err
//		}
//
//		duuid, err := d.dlmlDeviceGetUUID()
//		if err != nil {
//			return err
//		}
//
//		if *duuid != uuid {
//			continue
//		}
//
//		r := C.nvmlDeviceRegisterEvents(d.devicet, C.ulonglong(eventTypes), e.eventSett)
//
//		if err = dlmlErrorString(r); err != nil {
//			return err
//		}
//
//		return nil
//	}
//
//	return fmt.Errorf("No corresponding device found")
//}

////fixme need to chage later
//func dlmlDeviceRegisterEvents(dt *C.nvmlDevice_t, e *dlmlEventSet, eventTypes *int) error {
//	r := C.nvmlDeviceRegisterEvents(*dt, C.ulonglong(*eventTypes), (*e).eventSett)
//	return dlmlErrorString(r)
//}

////fixme need to chage later
//func WaitForEvent(e dlmlEventSet, timeout uint) (Event, error) {
//	var data C.nvmlEventData_t
//
//	r := C.nvmlEventSetWait(e.eventSett, &data, C.uint(timeout))
//	data.gpuInstanceId = 0xFFFFFFFF
//	data.computeInstanceId = 0xFFFFFFFF
//
//	if err := dlmlErrorString(r); err != nil {
//		return Event{}, err
//	}
//
//	uuid, _ := dlmlDevice{data.device}.dlmlDeviceGetUUID()
//
//	return Event{
//		UUID:              uuid,
//		Etype:             uint64(data.eventType),
//		Edata:             uint64(data.eventData),
//		GpuInstanceId:     getUintPtr(data.gpuInstanceId),
//		ComputeInstanceId: getUintPtr(data.computeInstanceId),
//	}, nil
//}

func getUintPtr(c C.uint) *uint {
	i := uint(c)
	return &i
}

func getUint64Ptr(c C.ulonglong) *uint64 {
	i := uint64(c)
	return &i
}

func getStringPtr(c *C.char) *string {
	s := C.GoString(c)
	return &s
}
