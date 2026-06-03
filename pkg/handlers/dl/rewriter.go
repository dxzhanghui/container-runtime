//go:build dl
// +build dl

/*
Copyright 2024 BaiLian.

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
package dl

import (
	"errors"
	"fmt"
	"os"

	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dl/common"
)

type RewriterInterface interface {
	GetType() RewriterType
	Rewrite(specData *specs.Spec) (newSpec *specs.Spec, err error)
}

type RewriterType string

const (
	RewriterSDK    RewriterType = "SDK"
	RewriterProc   RewriterType = "PROC"
	RewriterDevice RewriterType = "DEVICE"
	RewriterBind   RewriterType = "BIND"
)

const (
	MountTypeBind       = "bind"
	MountOptionRBind    = "rbind"
	MountOptionRPrivate = "rprivate"
	MountOptionReadOnly = "ro"
)

const (
	DeviceType     = "c"
	DeviceAccess   = "rwm"
	DeviceFileMode = os.FileMode(0o630)
)

var (
	ErrDupDeivcePath         = errors.New("duplicated device path in oci spec mount")
	ErrDupDeivce             = errors.New("duplicated device in oci spec mount")
	ErrConflictCgroupSetting = errors.New("conflict cgroup setting in oci spec mount")
)

var MaskMigConfig = []string{
	"/dev/denglin-caps/mig-config",
}

type DeviceRewriter struct {
	path         string
	major        int64
	minor        int64
	mountDevice  bool
	enableCgroup bool
}

func (r *DeviceRewriter) GetType() RewriterType {
	return RewriterDevice
}

func (r *DeviceRewriter) Rewrite(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	// mount device
	if r.mountDevice {
		specData, err = r.addMountDevice(specData)
		if err != nil {
			return nil, fmt.Errorf("device rewrite fail: %w", err)
		}
	}

	// add cgroup
	if r.enableCgroup {
		specData, err = r.addCgroup(specData)
		if err != nil {
			return nil, fmt.Errorf("device rewrite fail: %w", err)
		}
	}

	// mask mig config
	specData, err = r.maskPath(specData)
	if err != nil {
		return nil, fmt.Errorf("device rewrite fail: %w", err)
	}

	return specData, nil
}

func (r *DeviceRewriter) addMountDevice(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	fileMode := DeviceFileMode
	uid := uint32(0)
	gid := uint32(0)

	spceDevice := specs.LinuxDevice{
		Path:     r.path,
		Type:     DeviceType,
		Major:    r.major,
		Minor:    r.minor,
		FileMode: &fileMode,
		UID:      &uid,
		GID:      &gid,
	}

	// check
	if specData.Linux == nil {
		specData.Linux = &specs.Linux{}
	}

	for i, device := range specData.Linux.Devices {
		if device.Path == r.path &&
			device.Major == r.major &&
			device.Minor == r.minor &&
			device.Type == DeviceType {
			specData.Linux.Devices[i] = spceDevice

			return specData, nil
		}

		if device.Path == r.path {
			return nil, fmt.Errorf("device rewrite fail, spec: %+v, rewrite device: %+v, %s", device, *r, ErrDupDeivcePath)
		}
	}

	specData.Linux.Devices = append(specData.Linux.Devices, spceDevice)

	return specData, nil
}

func (r *DeviceRewriter) addCgroup(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	// check
	if specData.Linux == nil {
		specData.Linux = &specs.Linux{}
	}

	if specData.Linux.Resources == nil {
		specData.Linux.Resources = &specs.LinuxResources{}
	}

	for _, device := range specData.Linux.Resources.Devices {
		if device.Allow &&
			device.Type == DeviceType &&
			device.Major != nil &&
			*device.Major == r.major &&
			device.Minor != nil &&
			*device.Minor == r.minor &&
			device.Access == DeviceAccess {
			return specData, nil
		}

		if device.Major != nil &&
			*device.Major == r.major &&
			device.Minor != nil &&
			*device.Minor == r.minor {
			return nil, fmt.Errorf("%s, device rewrite fail, spec: %+v, rewrite device: %+v", ErrConflictCgroupSetting, device, *r)
		}
	}

	specData.Linux.Resources.Devices = append(specData.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
		Allow:  true,
		Type:   DeviceType,
		Major:  &r.major,
		Minor:  &r.minor,
		Access: DeviceAccess,
	})

	return specData, nil
}

func (r *DeviceRewriter) maskPath(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	return maskPath(specData, MaskMigConfig)
}

func NewDeviceRewriter(deviceInfo *common.DeviceInfo) (RewriterInterface, error) {
	return &DeviceRewriter{
		path:         deviceInfo.Path,
		major:        deviceInfo.Major,
		minor:        deviceInfo.Minor,
		mountDevice:  deviceInfo.MountDevice,
		enableCgroup: deviceInfo.EnableCgroup,
	}, nil
}

var ErrDupBindPath = errors.New("duplicated bind path in oci spec mount")

type BindRewriter struct {
	src string
	dst string
}

func (r *BindRewriter) GetType() RewriterType {
	return RewriterBind
}

func (r *BindRewriter) Rewrite(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	options := []string{
		MountOptionRBind,
		MountOptionRPrivate,
	}

	return mount(specData, r.src, r.dst, MountTypeBind, options)
}

func NewBindRewriter(src, dst string) RewriterInterface {
	return &BindRewriter{
		src: src,
		dst: dst,
	}
}

type ProcFileRewriter struct {
	pathList []string
}

func (r *ProcFileRewriter) GetType() RewriterType {
	return RewriterProc
}

func (r *ProcFileRewriter) Rewrite(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	return maskPath(specData, r.pathList)
}

func NewProcFileRewriter(dlDeviceList []*DLDeviceInfo) RewriterInterface {
	pathList := make([]string, 0, len(dlDeviceList))
	for i := 0; i < len(dlDeviceList); i++ {
		pathList = append(pathList, fmt.Sprintf("/proc/driver/denglin%d", i))
	}

	return &ProcFileRewriter{
		pathList: pathList,
	}
}

var (
	ErrSDKPathNotExists = errors.New("SDK path not exists")
	ErrDupSDKPath       = errors.New("duplicate SDK path in oci spec mount")
	ErrInvalidSDKEnv    = errors.New("invalid sdk env")
)

const (
	MountSDKPath      = "/denglinsdk/sdk"
	MountSDKPathBin   = MountSDKPath + "/bin"
	MountSDKPathLib   = MountSDKPath + "/lib"
	MountModProbePath = MountSDKPathBin + "/dl-modprobe"
)

var SDKEnv = []string{
	"PATH=" + MountSDKPathBin,
	"LD_LIBRARY_PATH=" + MountSDKPathLib,
}

var MaskModProbePath = []string{MountModProbePath}

type SDKFileRewriter struct {
	sdkPath string
}

func (r *SDKFileRewriter) GetType() RewriterType {
	return RewriterSDK
}

func (r *SDKFileRewriter) Rewrite(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	specData, err = r.mountSDK(specData)
	if err != nil {
		return nil, fmt.Errorf("mount sdk fail: %w", err)
	}

	// mask mig config
	specData, err = r.maskPath(specData)
	if err != nil {
		return nil, fmt.Errorf("mask path fail: %w", err)
	}

	return specData, nil
}

func (r *SDKFileRewriter) mountSDK(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	options := []string{
		MountOptionRBind,
		MountOptionReadOnly,
		MountOptionRPrivate,
	}

	return mount(specData, r.sdkPath, MountSDKPath, MountTypeBind, options)
}

func (r *SDKFileRewriter) addSDKEnv(specData *specs.Spec) (newSpec *specs.Spec) {
	// add sdk env
	if specData.Process == nil {
		specData.Process = &specs.Process{}
	}

	specData.Process.Env = common.MergeEnv(specData.Process.Env, SDKEnv)

	return specData
}

func (r *SDKFileRewriter) maskPath(specData *specs.Spec) (newSpec *specs.Spec, err error) {
	return maskPath(specData, MaskModProbePath)
}

func NewSDKFileRewriter(sdkConfigFile string) (RewriterInterface, error) {
	sdkPath, err := common.ParseSDKPath(sdkConfigFile)
	if err != nil {
		return nil, fmt.Errorf("new sdk rewriter fail: %w", err)
	}

	return &SDKFileRewriter{
		sdkPath: sdkPath,
	}, nil
}
