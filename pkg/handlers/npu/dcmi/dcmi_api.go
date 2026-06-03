/* Copyright(C) 2022. Huawei Technologies Co.,Ltd. All rights reserved.
   Licensed under the Apache License, Version 2.0 (the "License");
   you may not use this file except in compliance with the License.
   You may obtain a copy of the License at

   http://www.apache.org/licenses/LICENSE-2.0

   Unless required by applicable law or agreed to in writing, software
   distributed under the License is distributed on an "AS IS" BASIS,
   WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
   See the License for the specific language governing permissions and
   limitations under the License.
*/

// Package dcmi is used to work with Ascend devices
package dcmi

import (
	"fmt"
	"log/slog"

	"github.com/NVIDIA/orion-container-runtime/pkg/common"
)

type VDevice struct {
	Template  string
	PhyID     int32
	VdeviceID uint32
	VgroupID  uint32
}

// CreateVDevice will create virtual device
func CreateVDevice(w *NpuWorker, vdevice VDevice) error {
	if err := w.Initialize(); err != nil {
		return fmt.Errorf("cannot init dcmi : %v", err)
	}
	defer w.ShutDown()
	targetDeviceID, targetCardID, err := w.FindDevice(vdevice.PhyID)
	if err != nil {
		return err
	}

	slog.Debug(fmt.Sprintf("Ascend CeateVDevice with targetCardID:%d targetDeviceID:%d vdevice.Template:%s vdevice.VdeviceID:%d vdevice.VgroupID:%d vdevice.PhyID:%d", targetCardID, targetDeviceID, vdevice.Template, vdevice.VdeviceID, vdevice.VgroupID, vdevice.PhyID))
	// vdeviceID, err := w.CreateVDevice(targetCardID, targetDeviceID, vdevice.Template, vdevice.VdeviceID, vdevice.VgroupID)
	var vdeviceID int32
	err = common.Retry("CreateVDevice", func() error {
		id, err := w.CreateVDevice(targetCardID, targetDeviceID, vdevice.Template, vdevice.VdeviceID, vdevice.VgroupID)
		vdeviceID = id
		if err != nil {
			return err
		}
		return nil
	})
	slog.Debug(fmt.Sprintf("Ascend CreateVdevice get vdeviceId:%d and err:%v", vdeviceID, err))
	if err != nil || vdeviceID < 0 || vdeviceID != int32(vdevice.VdeviceID) {
		return fmt.Errorf("cannot create vd or vdevice is wrong: %v %v", vdeviceID, err)
	}
	return nil
}

// DestroyVDevice will destroy virtual device
func DestroyVDevice(w *NpuWorker, vdevice VDevice) error {
	if err := w.Initialize(); err != nil {
		return fmt.Errorf("cannot init dcmi : %v", err)
	}
	defer w.ShutDown()
	targetDeviceID, targetCardID, err := w.FindDevice(vdevice.PhyID)
	if err != nil {
		return err
	}

	slog.Debug(fmt.Sprintf("start do DestroyVDevice with targetCardID:%d, targetDeviceID:%d, vdevice.VdeviceID:%d", targetCardID, targetDeviceID, vdevice.VdeviceID))

	if err := w.DestroyVDevice(targetCardID, targetDeviceID, vdevice.VdeviceID); err != nil {
		return fmt.Errorf("cannot destroy vd or vdevice is wrong: %w; cardID: %d, deviceID: %d, vdeviceID: %d", err, targetCardID, targetDeviceID, vdevice.VdeviceID)
	}

	slog.Debug(fmt.Sprintf("DestroyVDevice finished with targetCardID:%d, targetDeviceID:%d, vdevice.VdeviceID:%d", targetCardID, targetDeviceID, vdevice.VdeviceID))

	return nil
}

func GetVDeviceIDs(w *NpuWorker, vdevice VDevice) ([]uint32, error) {
	if err := w.Initialize(); err != nil {
		return nil, fmt.Errorf("cannot init dcmi : %v", err)
	}
	defer w.ShutDown()
	targetDeviceID, targetCardID, err := w.FindDevice(vdevice.PhyID)
	if err != nil {
		return nil, err
	}

	return w.FindVDevicesIDs(targetCardID, targetDeviceID)
}
