// Copyright (c) 2022, KUNLUNXIN CORPORATION.  All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package xpuml

// xpuml.DeviceGetCount()
func DeviceGetCount() (int, Return) {
	var DeviceCount uint32
	ret := xpumlDeviceGetCount(&DeviceCount)
	return int(DeviceCount), ret
}

// xpuml.DeviceGetHandleByIndex()
func DeviceGetHandleByIndex(Index int) (Device, Return) {
	var Device Device
	ret := xpumlDeviceGetHandleByIndex(uint32(Index), &Device)
	return Device, ret
}

// xpuml.DeviceGetAttributes()
func DeviceGetAttributes(Device Device) (DeviceAttributes, Return) {
	var Attributes DeviceAttributes
	ret := xpumlDeviceGetAttributes(Device, &Attributes)
	return Attributes, ret
}

func (Device Device) GetAttributes() (DeviceAttributes, Return) {
	return DeviceGetAttributes(Device)
}

// xvml.DeviceGetEccMode()
func DeviceGetEccMode(Device Device) (EnableState, EnableState, Return) {
	var Current, Pending EnableState
	ret := xpumlDeviceGetEccMode(Device, &Current, &Pending)
	return Current, Pending, ret
}

func (Device Device) GetEccMode() (EnableState, EnableState, Return) {
	return DeviceGetEccMode(Device)
}

// xpuml.DeviceGetMemoryInfo()
func DeviceGetMemoryInfo(Device Device) (Memory, Return) {
	var Memory Memory
	ret := xpumlDeviceGetMemoryInfo(Device, &Memory)
	return Memory, ret
}

func (Device Device) GetMemoryInfo() (Memory, Return) {
	return DeviceGetMemoryInfo(Device)
}

// xpuml.DeviceGetBoardId()
func DeviceGetBoardId(Device Device) (uint32, Return) {
	var BoardId uint32
	ret := xpumlDeviceGetBoardId(Device, &BoardId)
	return BoardId, ret
}

func (Device Device) GetBoardId() (uint32, Return) {
	return DeviceGetBoardId(Device)
}

// xpuml.DeviceGetTotalEccErrors()
func DeviceGetTotalEccErrors(Device Device, ErrorType MemoryErrorType, CounterType EccCounterType) (uint64, Return) {
	var EccCounts uint64
	ret := xpumlDeviceGetTotalEccErrors(Device, ErrorType, CounterType, &EccCounts)
	return EccCounts, ret
}

func (Device Device) GetTotalEccErrors(ErrorType MemoryErrorType, CounterType EccCounterType) (uint64, Return) {
	return DeviceGetTotalEccErrors(Device, ErrorType, CounterType)
}

// xpuml.DeviceGetId()
func DeviceGetId(Device Device) (int32, Return) {
	var Id int32
	ret := xpumlDeviceGetId(Device, &Id)
	return Id, ret
}

func (Device Device) GetId() (int32, Return) {
	return DeviceGetId(Device)
}

// xpuml.DeviceGetMinorNumber()
func DeviceGetMinorNumber(Device Device) (uint32, Return) {
	var Minor uint32
	ret := xpumlDeviceGetMinorNumber(Device, &Minor)
	return Minor, ret
}

func (Device Device) GetMinorNumber() (uint32, Return) {
	return DeviceGetMinorNumber(Device)
}

// xpuml.DeviceGetPciInfo()
func DeviceGetPciInfo(Device Device) (PciInfo, Return) {
	var PciInfo PciInfo
	ret := xpumlDeviceGetPciInfo(Device, &PciInfo)
	return PciInfo, ret
}

func (Device Device) GetPciInfo() (PciInfo, Return) {
	return DeviceGetPciInfo(Device)
}

// xpuml.DeviceGetSerial()
func DeviceGetSerial(Device Device) (string, Return) {
	Serial := make([]byte, DEVICE_SERIAL_BUFFER_SIZE)
	ret := xpumlDeviceGetSerial(Device, &Serial[0], DEVICE_SERIAL_BUFFER_SIZE)
	return string(Serial[:clen(Serial)]), ret
}

func (Device Device) GetSerial() (string, Return) {
	return DeviceGetSerial(Device)
}

// xpuml.DeviceGetName()
func DeviceGetName(Device Device) (string, Return) {
	Name := make([]byte, DEVICE_NAME_BUFFER_SIZE)
	ret := xpumlDeviceGetName(Device, &Name[0], DEVICE_NAME_BUFFER_SIZE)
	return string(Name[:clen(Name)]), ret
}

func (Device Device) GetName() (string, Return) {
	return DeviceGetName(Device)
}

// xpuml.DeviceGetUtilizationRates()
func DeviceGetUtilizationRates(Device Device) (Utilization, Return) {
	var Utilization Utilization
	ret := xpumlDeviceGetUtilizationRates(Device, &Utilization)
	return Utilization, ret
}

func (Device Device) GetUtilizationRates() (Utilization, Return) {
	return DeviceGetUtilizationRates(Device)
}

// xpuml.DeviceGetComputeRunningProcesses()
func DeviceGetComputeRunningProcesses(Device Device) ([]ProcessInfo, Return) {
	var Infos []ProcessInfo                         // This is the v2 version of process info data structure
	var InfoCount uint32 = DEVICE_MAX_PROCESS_COUNT // Will be reduced upon returning
	var ret Return                                  // Will be changed upon returning
	for {
		Infos = make([]ProcessInfo, InfoCount)
		ret = xpumlDeviceGetComputeRunningProcesses(Device, &InfoCount, &Infos[0]) // Call v2 version directly
		if ret == SUCCESS {
			break
		}
		if ret != ERROR_INSUFFICIENT_SIZE {
			return nil, ret
		}
		InfoCount *= 2
	}

	if InfoCount == 0 {
		return []ProcessInfo{}, SUCCESS
	}
	return Infos[:InfoCount], SUCCESS
}

func (Device Device) GetComputeRunningProcesses() ([]ProcessInfo, Return) {
	return DeviceGetComputeRunningProcesses(Device)
}

// xpuml.DeviceGetState()
func DeviceGetState(Device Device) (DeviceState, Return) {
	var State DeviceState
	ret := xpumlDeviceGetState(Device, &State)
	return State, ret
}

// xpuml.DeviceGetXpuState()
func DeviceGetXpuLinkState(Device Device, link int) (EnableState, Return) {
	var State EnableState
	ret := xpumlDeviceGetXpuLinkState(Device, uint32(link), &State)
	return State, ret
}

func (Device Device) GetXpuLinkState(link int) (EnableState, Return) {
	return DeviceGetXpuLinkState(Device, link)
}

// xpuml.DeviceGetHostVxpuMode()
func DeviceGetHostVxpuMode(Device Device) (HostVxpuMode, Return) {
	var Mode HostVxpuMode
	ret := xpumlDeviceGetHostVxpuMode(Device, &Mode)
	return Mode, ret
}

// xpuml.DeviceSetSriovVfNum()
func DeviceSetSriovVfNum(Device Device, VfNum int32) Return {
	ret := xpumlDeviceSetSriovVfNum(Device, VfNum)
	return ret
}

// xpuml.DeviceGetClockInfo()
func DeviceGetClockInfo(Device Device, _type ClockType) (uint32, Return) {
	var Clock uint32
	ret := xpumlDeviceGetClockInfo(Device, _type, &Clock)
	return Clock, ret
}

func (Device Device) GetClockInfo(_type ClockType) (uint32, Return) {
	return DeviceGetClockInfo(Device, _type)
}

// xpuml.DeviceGetTemperature()
func DeviceGetTemperature(Device Device, SensorType TemperatureSensors) (uint32, Return) {
	var Temp uint32
	ret := xpumlDeviceGetTemperature(Device, SensorType, &Temp)
	return Temp, ret
}

func (Device Device) GetTemperature(SensorType TemperatureSensors) (uint32, Return) {
	return DeviceGetTemperature(Device, SensorType)
}

// xpuml.DeviceGetPowerUsage()
func DeviceGetPowerUsage(Device Device) (uint32, Return) {
	var Power uint32
	ret := xpumlDeviceGetPowerUsage(Device, &Power)
	return Power, ret
}

func (Device Device) GetPowerUsage() (uint32, Return) {
	return DeviceGetPowerUsage(Device)
}

// xpuml.DeviceGetCxpuMaxInstanceCount()
func DeviceGetCxpuMaxInstanceCount(Device Device) (uint32, Return) {
	var Count uint32
	ret := xpumlDeviceGetCxpuMaxInstanceCount(Device, &Count)
	return Count, ret
}

func (Device Device) GetCxpuMaxInstanceCount() (uint32, Return) {
	return DeviceGetCxpuMaxInstanceCount(Device)
}

// xpuml.DeviceGetCxpuInstanceCount()
func DeviceGetCxpuInstanceCount(Device Device) (uint32, Return) {
	var Count uint32
	ret := xpumlDeviceGetCxpuInstanceCount(Device, &Count)
	return Count, ret
}

func (Device Device) GetCxpuInstanceCount() (uint32, Return) {
	return DeviceGetCxpuInstanceCount(Device)
}

// xpuml.DeviceGetInstanceId()
func DeviceGetCxpuInstanceId(Device Device, Index uint32) (string, Return) {
	Id := make([]byte, CXPU_INST_ID_LEN)
	ret := xpumlDeviceGetCxpuInstanceId(Device, Index, &Id[0])
	return string(Id[:clen(Id)]), ret
}

func (Device Device) GetCxpuInstanceId(Index uint32) (string, Return) {
	return DeviceGetCxpuInstanceId(Device, Index)
}

// xpuml.DeviceGetCxpuMemoryInfo()
func DeviceGetCxpuMemoryInfo(Device Device) (Memory, Return) {
	var Memory Memory
	ret := xpumlDeviceGetCxpuMemoryInfo(Device, &Memory)
	return Memory, ret
}

func (Device Device) GetCxpuMemoryInfo() (Memory, Return) {
	return DeviceGetCxpuMemoryInfo(Device)
}

// xpuml.DeviceGetCxpuInstanceMemoryInfo()
func DeviceGetCxpuInstanceMemoryInfo(Device Device, InstanceId string) (Memory, Return) {
	var Memory Memory
	Id := []byte(InstanceId)
	ret := xpumlDeviceGetCxpuInstanceMemoryInfo(Device, &Id[0], &Memory)
	return Memory, ret
}

func (Device Device) GetCxpuInstanceMemoryInfo(InstanceId string) (Memory, Return) {
	return DeviceGetCxpuInstanceMemoryInfo(Device, InstanceId)
}

// xpuml.DeviceGetUUID()
func DeviceGetUUID(Device Device) (string, Return) {
	UUID := make([]byte, DEVICE_UUID_BUFFER_SIZE)
	ret := xpumlDeviceGetUUID(Device, &UUID[0], DEVICE_UUID_BUFFER_SIZE)
	return string(UUID[:clen(UUID)]), ret
}

func (Device Device) GetUUID() (string, Return) {
	return DeviceGetUUID(Device)
}

// xpuml.DeviceGetHandleByPciBusID()
func DeviceGetHandleByPciBusID(BusID string) (Device, Return) {
	var Device Device
	ret := xpumlDeviceGetHandleByPciBusId(BusID+string(rune(0)), &Device)
	return Device, ret
}

func (Device Device) GetHandleByPciBusID(BusID string) (Device, Return) {
	return DeviceGetHandleByPciBusID(BusID)
}
