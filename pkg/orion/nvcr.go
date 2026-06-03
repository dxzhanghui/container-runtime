/*
# Copyright (c) 2021, NVIDIA CORPORATION.  All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
*/

package orion

import (
	"bufio"
	"bytes"
	"context"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"syscall"

	"github.com/google/uuid"
	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg"
	"github.com/NVIDIA/orion-container-runtime/pkg/common"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/gpu"
	"github.com/NVIDIA/orion-container-runtime/pkg/oci"
)

var protocolDirMap = map[string]string{
	"cuda":   "lib",
	"opengl": "opengl",
	"cuda2x": "cuda2x", // TODO 确定一下名字是不是就叫这个?
}
var notionInjectLD = map[string]bool{
	"lib":    true,
	"opengl": false,
}

const (
	hookDefaultFilePath = "/usr/bin/orion-container-runtime-hook"
)

type DeviceInfo struct {
	DeviceType string
	DeviceIDs  []string
}

// NvidiaContainerRuntime encapsulates the NVIDIA Container Runtime. It wraps the specified runtime, conditionally
// modifying the specified OCI specification before invoking the runtime.
type NvidiaContainerRuntime struct {
	runtime        oci.Runtime
	ociSpec        oci.Spec
	runInContainer bool
}

var _ oci.Runtime = (*NvidiaContainerRuntime)(nil)

// NewNvidiaContainerRuntime is a constructor for a standard runtime shim.
func NewNvidiaContainerRuntime(runtime oci.Runtime, ociSpec oci.Spec, runInContainer string) (oci.Runtime, error) {
	inContainer := false
	if runInContainer == "true" {
		inContainer = true
	}
	r := NvidiaContainerRuntime{
		runtime:        runtime,
		ociSpec:        ociSpec,
		runInContainer: inContainer,
	}

	return &r, nil
}

// Exec defines the entrypoint for the NVIDIA Container Runtime. A check is performed to see whether modifications
// to the OCI spec are required -- and applicable modifcations applied. The supplied arguments are then
// forwarded to the underlying runtime's Exec method.
func (r NvidiaContainerRuntime) Exec(args []string) error {
	if r.modificationRequired(args) {
		bundlePath, err := getBundlePath(args)
		if err != nil {
			return fmt.Errorf("error parsing command line arguments: %v", err)
		}
		common.BundlePath = bundlePath
		slog.Debug(fmt.Sprintf("exec: seted common.BundlePath:%s", common.BundlePath))

		// Warning: precreate hooks may alter 'config' in place.
		if err := runPrecreateHooks(context.Background(), bundlePath); err != nil {
			slog.Warn("failed to execute the precreate hooks", "error", err)
			return err
		}

		err = r.modifyOCISpec()
		if err != nil {
			slog.Error(fmt.Sprintf("modifyOCISpec failed with error:%v and args:%v", err, args))
			return fmt.Errorf("error modifying OCI spec: %v", err)
		}
	}

	slog.Debug(fmt.Sprintf("Forwarding command to runtime with args:%v", args))
	return r.runtime.Exec(args)
}

// getBundlePath checks the specified slice of strings (argv) for a 'bundle' flag as allowed by runc.
// The following are supported:
// --bundle{{SEP}}BUNDLE_PATH
// -bundle{{SEP}}BUNDLE_PATH
// -b{{SEP}}BUNDLE_PATH
// where {{SEP}} is either ' ' or '='
func getBundlePath(argv []string) (string, error) {
	var bundlePath string

	for i := 0; i < len(argv); i++ {
		param := argv[i]

		parts := strings.SplitN(param, "=", 2)
		if !isBundleFlag(parts[0]) {
			continue
		}

		// The flag has the format --bundle=/path
		if len(parts) == 2 {
			bundlePath = parts[1]
			continue
		}

		// The flag has the format --bundle /path
		if i+1 < len(argv) {
			bundlePath = argv[i+1]
			i++
			continue
		}

		// --bundle / -b was the last element of argv
		return "", fmt.Errorf("bundle option requires an argument")
	}

	return bundlePath, nil
}

// modificationRequired checks the intput arguments to determine whether a modification
// to the OCI spec is required.
func (r NvidiaContainerRuntime) modificationRequired(args []string) bool {
	slog.Debug(fmt.Sprintf("modificationRequired get args:%v", args))
	var previousWasBundle bool
	for _, a := range args {
		// We check for '--bundle create' explicitly to ensure that we
		// don't inadvertently trigger a modification if the bundle directory
		// is specified as `create`
		if !previousWasBundle && isBundleFlag(a) {
			previousWasBundle = true
			continue
		}

		if !previousWasBundle && a == "create" {
			slog.Info(fmt.Sprintf("'create' command detected; modification required with args:%v", args))
			return true
		}

		previousWasBundle = false
	}

	slog.Debug("No modification required")
	return false
}

// modifyOCISpec loads and modifies the OCI spec specified in the nvidiaContainerRuntime
// struct. The spec is modified in-place and written to the same file as the input after
// modifcationas are applied.
func (r NvidiaContainerRuntime) modifyOCISpec() error {
	err := r.ociSpec.Load()
	if err != nil {
		return fmt.Errorf("error loading OCI specification for modification: %v", err)
	}

	if r.runInContainer {
		err = r.ociSpec.Modify(r.InjectEnvForDockerinContainer)
		if err != nil {
			return fmt.Errorf("error inject env: %v", err)
		}
	}

	err = r.ociSpec.Modify(r.prepareOrionEnv) // this step allow Env in orion_runtime.json inject to r.Spec.Env
	if err != nil {
		return fmt.Errorf("error prepare common env: %v", err)
	}

	//根据capacities加hook
	err = r.ociSpec.Modify(r.AddNVIDIAHook)
	if err != nil {
		return fmt.Errorf("error injecting NVIDIA Container Runtime hook: %v", err)
	}
	err = r.ociSpec.Modify(r.prepareOrionMounts)
	if err != nil {
		return fmt.Errorf("error prepare orion mounts: %v", err)
	}

	//根据NIVIDIA_VISIBLE_DEVICS来进行挂载
	err = r.ociSpec.Modify(r.prepareNativeMounts)
	if err != nil {
		return fmt.Errorf("error prepare native mounts: %v", err)
	}
	err = r.ociSpec.Modify(r.prepareDeviceMounts)
	if err != nil {
		return fmt.Errorf("error prepare device mounts: %v", err)
	}
	err = r.ociSpec.Modify(r.prepareIBdevPath)
	if err != nil {
		return fmt.Errorf("error prepare ib  mounts: %v", err)
	}
	err = r.ociSpec.Modify(r.prepareAscendNPU)
	if err != nil {
		return fmt.Errorf("error prepare Ascend NPU: %v", err)
	}
	err = r.ociSpec.Modify(r.AddNVIDIAToolkitOperation)
	if err != nil {
		return fmt.Errorf("error do AddNVIDIAToolkitOperation:%v", err)
	}
	err = r.ociSpec.Flush()
	if err != nil {
		return fmt.Errorf("error writing modified OCI specification: %v", err)
	}
	return nil
}

// AddNVIDIAHook modifies the specified OCI specification in-place, inserting a
// prestart hook.
func (r NvidiaContainerRuntime) AddNVIDIAHook(spec *specs.Spec) error {
	path, err := exec.LookPath("orion-container-runtime-hook")
	if err != nil {
		// path = hookDefaultFilePath
		path = common.OrionHookPath
		_, err = os.Stat(path)
		if err != nil {
			return err
		}
	}

	slog.Debug(fmt.Sprintf("prestart hook path: %s", path))

	args := []string{path}
	if spec.Hooks == nil {
		spec.Hooks = &specs.Hooks{}
	} else if len(spec.Hooks.Prestart) != 0 {
		for _, hook := range spec.Hooks.Prestart {
			if !strings.Contains(hook.Path, "orion-container-runtime-hook") {
				continue
			}
			slog.Info("existing nvidia prestart hook in OCI spec file")
			return nil
		}
	}

	spec.Hooks.Poststop = append(spec.Hooks.Poststop, specs.Hook{
		Path: path,
		Args: append(args, "poststop"),
	})

	if spec.Annotations == nil || spec.Annotations["io.virtaitech.orion.image_blk"] == "" {
		spec.Hooks.Prestart = append(spec.Hooks.Prestart, specs.Hook{
			Path: path,
			Args: append(args, "prestart"),
		})
	}

	return nil
}

func getConfEnv() (map[string]string, error) {
	orionConf, err := common.LoadOrionConfig()
	if err != nil {
		return nil, err
	}
	env := make(map[string]string)
	err = json.Unmarshal(orionConf.Env, &env)
	if err != nil {
		return nil, err
	}
	return env, nil
}

// renderConfEnv generate environment from config file, expand it when value can expand
func renderConfEnv(confEnv map[string]string, envs []string) map[string]string {
	envMap := make(map[string]string, len(envs))
	for _, env := range envs {
		key, val := handleEnvString(env)
		envMap[key] = val
	}

	for key, val := range confEnv {
		value := os.Expand(val, func(s string) string {
			return envMap[s]
		})
		confEnv[key] = value
		envMap[key] = value
	}
	return confEnv
}

// prepareOrionEnv modifies the specified OCI specification in-place, inject orion env,
// when env name same, skip it
func (r NvidiaContainerRuntime) prepareOrionEnv(spec *specs.Spec) error {
	/*sandboxID, _ := uuid.NewUUID()*/
	sandboxID := uuid.New().String()
	if _, ok := spec.Annotations["io.kubernetes.cri.sandbox-id"]; ok {
		sandboxID = spec.Annotations["io.kubernetes.cri.sandbox-id"]
	}
	spec.Process.Env = append(spec.Process.Env, fmt.Sprintf("SANDBOX_ID=%s", sandboxID))
	setUserNameFromSpecEnv(spec.Process.Env)

	var envs []string
	err := Clone(&spec.Process.Env, &envs)
	if err != nil {
		return err
	}
	confEnv, err := getConfEnv()
	if err != nil {
		return err
	}
	envs = addEnv(confEnv, envs)

	// 未启用时 confEnv 中的所有变量均不注入
	if !orionEnabled(envs) {
		return nil
	}
	spec.Process.Env = envs
	//prepareArchEnv(spec)
	return nil
}

/*
*
将新的env加入到envs中，支持LD_LIBRARY_PATH=/usr/lib/orion:$LD_LIBRARY_PATH
*/
func addEnv(add map[string]string, envs []string) []string {
	var clonedEnv []string
	_ = Clone(&envs, &clonedEnv)
	rendered := renderConfEnv(add, clonedEnv)

	envSet := make(map[string]bool, len(rendered))
	for key := range rendered {
		envSet[key] = false
	}
	for idx, env := range clonedEnv {
		key, _ := handleEnvString(env)
		if _, ok := envSet[key]; ok {
			envSet[key] = true
			// 使用 confEnv 的值覆盖掉 spec.Process.Env 中同名的值
			clonedEnv[idx] = fmt.Sprintf("%s=%s", key, rendered[key])
		}
	}

	for k, v := range envSet {
		if !v {
			// 只追加写入完全不存在于 spec.Process.Env 的变量
			clonedEnv = append(clonedEnv, fmt.Sprintf("%s=%s", k, rendered[k]))
		}
	}
	return clonedEnv
}

func (r NvidiaContainerRuntime) mountDevPath(spec *specs.Spec, path string) error {
	if file, err := os.Stat(path); err == nil {
		devs := []string{}
		if file.IsDir() {
			err := filepath.Walk(path, func(filePath string, info os.FileInfo, err error) error {
				if err != nil {
					return fmt.Errorf("failed to traverse dir:%v", err)
				}
				if !info.IsDir() {
					devs = append(devs, filePath)
				}
				return nil
			})
			if err != nil {
				return fmt.Errorf("failed to traverse dir:%v", err)
			}
		} else {
			devs = append(devs, path)
		}

		for _, devicePath := range devs {
			dev, err := pkg.DeviceFromPath(devicePath)
			if err != nil {
				return err
			}
			spec.Linux.Devices = append(spec.Linux.Devices, *dev)
			spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
				Type:   dev.Type,
				Allow:  true,
				Major:  &dev.Major,
				Minor:  &dev.Minor,
				Access: "rwm",
			})
		}
	}
	return nil
}

func (r NvidiaContainerRuntime) prepareDeviceMounts(spec *specs.Spec) error {
	slog.Debug(fmt.Sprintf("prepareDeviceMounts get spec mounts:%v", spec.Mounts))
	config, err := common.LoadOrionConfig()
	if err != nil {
		return err
	}
	// configStr, _ := json.MarshalIndent(config, "", " ")
	// slog.Debug(fmt.Sprintf("get orion config:%s", string(configStr)))

	slog.Debug(fmt.Sprintf("get annotations:%v", spec.Annotations))
	slog.Debug(fmt.Sprintf("get env:%v", spec.Process.Env))

	var devicePathKey, devicePathVal string
	gcGeminiDevicePathEnable := false
	for _, env := range spec.Process.Env {
		key, curVal := handleEnvString(env)
		if key == "GC_GEMINI_DEVICE_PATH" {
			devicePathKey = "GC_GEMINI_DEVICE_PATH"
			devicePathVal = curVal
			slog.Debug(fmt.Sprintf("get GC_GEMINI_DEVICE_PATH with:  %s: %s", key, curVal))
		}
		if key == "GC_GEMINI_DEVICE_PATH_ENABLE" && (curVal == "1" || curVal == "true" || curVal == "TRUE" || curVal == "True") {
			slog.Debug(fmt.Sprintf("get GC_GEMINI_DEVICE_PATH_ENABLE with:  %s: %s", key, curVal))
			gcGeminiDevicePathEnable = true
		}
	}

	devicesPath := make([]string, 0)

	// devicesPath := config.DevicesPaths
	if gcGeminiDevicePathEnable {
		if devicePathKey != "" && devicePathVal != "" {
			pathList := strings.Split(devicePathVal, ",")
			devicesPath = pathList
		}
	} else {
		devicesPath = config.DevicesPaths
	}

	slog.Debug(fmt.Sprintf("devicePath:%v", devicesPath))

	if len(devicesPath) > 0 {
		for _, p := range devicesPath {
			err := r.mountDevPath(spec, p)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

/*
*
Pod挂载IB路径的条件：
0、runtime打开开关
1、节点上有/dev/infiniband
2、所有使用物理GPU（包括orion-server和client两类），通过:全挂载 /dev/infiniband
3、使用虚拟GPU且ORION_LPC_ENABLE=1 :全挂载 /dev/infiniband/
*/
func (r NvidiaContainerRuntime) prepareIBdevPath(spec *specs.Spec) error {
	conf, err := common.LoadOrionConfig()
	if err != nil {
		return err
	}
	if conf.EnableIBMount != 1 {
		return nil
	}
	ibPath := "/dev/infiniband/"
	if file, err := os.Stat(ibPath); os.IsNotExist(err) || !file.IsDir() {
		//宿主机上没有ib设备目录，啥也不做
		return nil
	}
	if nativeDeviceEnabled(spec.Process.Env) || (orionEnabled(spec.Process.Env) && orionLPCEnabled(spec.Process.Env)) {
		err := r.mountDevPath(spec, ibPath)
		if err != nil {
			return err
		}
	}
	return nil
}

// prepareDeployEnv modifies the specified OCI specification in-place, inject orion env,
// when env name same, skip it
func (r NvidiaContainerRuntime) prepareDeployEnv(deployEnv map[string]string, spec *specs.Spec) error {

	var envs []string
	err := Clone(&spec.Process.Env, &envs)
	if err != nil {
		return err
	}

	// 未启用时 confEnv 中的所有变量均不注入
	if !orionEnabled(envs) {
		return nil
	}
	add := map[string]string{}
	for k, v := range deployEnv {
		add[k] = fmt.Sprintf("%s:$%s", v, k)
	}
	envs = addEnv(add, envs)
	spec.Process.Env = envs
	jsonContent, err := json.Marshal(deployEnv)
	if err != nil {
		return err
	}
	rootPath := common.JoinRootPath(common.BundlePath, spec.Root.Path)
	// rootPath := fmt.Sprintf("%s/%s", common.BundlePath, spec.Root.Path)
	slog.Debug(fmt.Sprintf("prepareDeployEnv get rootPath:%s", rootPath))
	tmpPath := rootPath + "/tmp"
	_, err = os.Stat(tmpPath)
	if err != nil && os.IsNotExist(err) {
		err := os.MkdirAll(tmpPath, 0777)
		if err != nil {
			slog.Warn(fmt.Sprintf("mkdir all:%s failed with error:%v", tmpPath, err))
		}
		slog.Debug(fmt.Sprintf("created tmp directory:%s for container with mode 01777", tmpPath))

		if err := syscall.Chmod(tmpPath, 01777); err != nil {
			slog.Warn(fmt.Sprintf("chmod %s to 0177 failed with error:%v", tmpPath, err))
		}
		slog.Info(fmt.Sprintf("created tmp directory:%s for container and change mode tos 01777", tmpPath))

	}

	return os.WriteFile(rootPath+"/tmp/.deployEnv.json", jsonContent, 0644)
}

func orionEnabled(envs []string) bool {

	deviceEnable := false
	deviceRawMode := false
	for _, env := range envs {
		key, curVal := handleEnvString(env)
		if key == common.UserNameReplace(EnvNameOrionDeviceEnable, false) && curVal >= DeviceEnableAuto {
			deviceEnable = true
		}
		if key == common.UserNameReplace(EnvOrionRawDeviceMode, false) && curVal >= DeviceEnableAuto {
			deviceRawMode = true
		}
	}
	if deviceEnable && !deviceRawMode {
		return true
	}
	return false
}
func orionLPCEnabled(envs []string) bool {
	for _, env := range envs {
		key, curVal := handleEnvString(env)
		if key == EnvOrionLPCEnable && curVal == "1" {
			return true
		}
	}
	return false
}
func nativeDeviceEnabled(envs []string) bool {
	if orionEnabled(envs) {
		return false
	}
	devices := getDeviceInfo(envs)
	if len(devices) <= 0 {
		return false
	}
	for _, device := range devices {
		if len(device.DeviceIDs) == 1 && device.DeviceIDs[0] == "none" {
			continue
		}
		return true
	}
	return false
}

func npuTemplateEnabled(envs []string) bool {
	for _, env := range envs {
		key, curVal := handleEnvString(env)
		if (key == common.UserNameReplace(EnvOrionVdeviceTemplate, false) || key == common.UserNameReplace(EnvOrionAiCore, false)) && curVal != "" {
			slog.Debug(fmt.Sprintf("npuTemplateEnabled: get ORION_VDEVICE_TEMPLATE or ORION_AI_CORE:%s : %s", key, curVal))
			return true
		}
	}
	return false
}

func handleEnvString(env string) (string, string) {
	keyVal := strings.Split(env, "=")
	return keyVal[0], strings.Join(keyVal[1:], "=")
}

// prepareOrionMounts modifies the specified OCI specification in-place, inject orionsock mounts from host
func (r NvidiaContainerRuntime) prepareOrionMounts(spec *specs.Spec) error {
	if !orionEnabled(spec.Process.Env) || npuTemplateEnabled(spec.Process.Env) {
		// check if orion is enabled,if not do nothing
		return nil
	}
	slog.Debug("do prepareOrionMounts...")
	config, err := common.LoadOrionConfig()
	if err != nil {
		return err
	}
	mounts := config.Mounts
	for _, mount := range mounts {
		if mount.Source == "" {
			continue
		}
		specMount := specs.Mount{
			Destination: mount.Destination,
			Type:        "bind",
			Source:      mount.Source,
			Options: []string{
				"rbind",
				"rslave",
			},
		}
		if mount.Mode == "ro" {
			specMount.Options = append(specMount.Options, "ro")
		}
		spec.Mounts = append(spec.Mounts, specMount)
		err = ensureDir(mount.Source)
		if err != nil {
			return fmt.Errorf("failed to ensure mounts,src:%s,err:%v", mount.Source, err)
		}
	}
	return r.prepareDriverOnlyMounts(spec)
}

func (r NvidiaContainerRuntime) prepareNativeMounts(spec *specs.Spec) error {
	slog.Debug("enter prepareNativeMounts")
	if orionEnabled(spec.Process.Env) {
		return nil
	}
	slog.Debug("prepareNativeMounts do native devices mounts")
	devices := getDeviceInfo(spec.Process.Env)
	for _, device := range devices {
		slog.Debug(fmt.Sprintf("prepareNativeMounts: get device:%v with deviceIds:%v", device, device.DeviceIDs))
		if device == nil || device.DeviceType == "GPU" || device.DeviceType == "NPU" {
			continue
		}

		exist, envVal := common.GetLastProcessEnv(spec.Process.Env, "ORION_DEVICE_TYPE")
		slog.Debug(fmt.Sprintf("prepareNativeMounts get  ORION_DEVICE_TYPE:%v:%s", exist, envVal))
		if exist && envVal != device.DeviceType {
			slog.Warn(fmt.Sprintf("prepareNativeMounts ORION_DEVICE_TYPE:%s mismatch with deviceType:%s", envVal, device.DeviceType))
			continue
		}

		handler := handlers.GetHandlerByType(device.DeviceType)
		if handler == nil {
			slog.Warn("Failed to get device handler, maybe not implemented", "deviceType", device.DeviceType)
			continue
		}
		mounts, toolMap := handler.DeviceIDToMounts(spec, device.DeviceIDs)
		slog.Info(fmt.Sprintf("prepareNativeMounts get all mounts:%v and toolMap:%v", mounts, toolMap))
		for src := range mounts {
			if src == "" {
				continue
			}
			dev, err := pkg.DeviceFromPath(src)
			if err != nil {
				return err
			}
			spec.Linux.Devices = append(spec.Linux.Devices, *dev)
			spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
				Type:   dev.Type,
				Allow:  true,
				Major:  &dev.Major,
				Minor:  &dev.Minor,
				Access: "rwm",
			})
		}

		for src := range toolMap {
			if src == "" {
				continue
			}
			dst, ok := toolMap[src]
			if !ok || dst == "" {
				continue
			}

			spec.Mounts = append(spec.Mounts, specs.Mount{
				Destination: dst,
				Type:        "bind",
				Source:      src,
				Options: []string{
					"rbind",
					"rslave",
					"ro",
				},
			})
		}
	}

	//support mount hostPath into pod
	config, err := common.LoadOrionConfig()
	if err != nil {
		return err
	}
	nativeMounts := config.NativeMnts
	slog.Debug(fmt.Sprintf("add native mounts:%v by runtime config", nativeMounts))
	for _, mount := range nativeMounts {
		if mount.Source == "" {
			continue
		}
		specMount := specs.Mount{
			Destination: mount.Destination,
			Type:        "bind",
			Source:      mount.Source,
			Options: []string{
				"rbind",
				"rslave",
			},
		}
		if mount.Mode == "ro" {
			specMount.Options = append(specMount.Options, "ro")
		}
		spec.Mounts = append(spec.Mounts, specMount)
		err = ensureDir(mount.Source)
		if err != nil {
			return fmt.Errorf("failed to ensure mounts,src:%s,err:%v", mount.Source, err)
		}
	}

	slog.Debug(fmt.Sprintf("prepareNativeMounts get spec mounts:%v", spec.Mounts))
	return nil
}

func getDeviceInfo(envs []string) map[string]*DeviceInfo {
	var devices = make(map[string]*DeviceInfo)
	for _, env := range envs {
		key, curVal := handleEnvString(env)
		valArr := strings.Split(curVal, ",")
		switch key {
		case "NVIDIA_VISIBLE_DEVICES":
			devices["NVIDIA_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "GPU",
				DeviceIDs:  valArr,
			}
		case "HYGON_VISIBLE_DEVICES":
			devices["HYGON_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "DCU",
				DeviceIDs:  valArr,
			}
		case "CAMBRICON_VISIBLE_DEVICES":
			devices["CAMBRICON_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "MLU",
				DeviceIDs:  valArr,
			}
		case "ASCEND_VISIBLE_DEVICES":
			devices["ASCEND_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "NPU",
				DeviceIDs:  []string{curVal},
			}
		case "DENGLIN_VISIBLE_DEVICES":
			devices["DENGLIN_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "DENGLIN_GPU",
				DeviceIDs:  valArr,
			}
		case "ILUVATAR_VISIBLE_DEVICES":
			devices["ILUVATAR_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "ILUVATAR_GPU",
				DeviceIDs:  valArr,
			}
		case "ENFLAME_VISIBLE_DEVICES":
			devices["ENFLAME_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "GCU",
				DeviceIDs:  valArr,
			}
		case "CXPU_VISIBLE_DEVICES":
			devices["CXPU_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "XPU",
				DeviceIDs:  valArr,
			}
		case "PPU_VISIBLE_DEVICES":
			devices["PPU_VISIBLE_DEVICES"] = &DeviceInfo{
				DeviceType: "PPU",
				DeviceIDs:  valArr,
			}
		}
	}
	return devices
}

/*
getProtoNotionList returns a list of protocal notion,which is specified by ORION_PROTOCOL,for instance:
ORION_PROTOCOL=cuda   then returns ["lib"]
ORION_PROTOCOL=cuda,opengl   then returns ["libra"]
by default if ORION_PROTOCOL is not set,returns ["lib"]
*/
func getProtoNotionList(envs []string) []string {
	protocolDir := []string{}
	for _, env := range envs {
		key, val := handleEnvString(env)
		if key == EnvOrionProtocol {
			protocalArray := strings.Split(val, ",")
			for _, proto := range protocalArray {
				if _, ok := protocolDirMap[strings.ToLower(proto)]; ok {
					//仅挂载我们支持的
					protocolDir = append(protocolDir, protocolDirMap[strings.ToLower(proto)])
				}
			}
		}
	}
	if len(protocolDir) == 0 {
		protocolDir = append(protocolDir, "lib")
	}
	return protocolDir

}

func (r NvidiaContainerRuntime) generateMountMap(spec *specs.Spec) (map[string]string, []string) {
	driverMap := map[string]string{}
	envMap := map[string]string{}
	driverDstList := []string{}

	inputFile := fmt.Sprintf("/tmp/mount-%s", strconv.Itoa(os.Getpid()))
	defer os.Remove(inputFile)

	// rootPath := fmt.Sprintf("%s/%s", common.BundlePath, spec.Root.Path)
	rootPath := common.JoinRootPath(common.BundlePath, spec.Root.Path)
	slog.Debug(fmt.Sprintf("get common.BundlePath:%s and spec.Root.Path:%s", common.BundlePath, spec.Root.Path))
	slog.Debug(fmt.Sprintf("generateMountMap get rootPath:%s", rootPath))
	deploy_path := "/opt/orion/orion_runtime/hooks/deploy.sh"
	// cmd := fmt.Sprintf(common.UserNameReplace("/opt/orion/orion_runtime/hooks/deploy.sh -r %s  >> %s", true), rootPath, inputFile)
	cmd := fmt.Sprintf(common.UserNameReplace("%s -r %s  >> %s", true), deploy_path, rootPath, inputFile)
	if r.runInContainer {
		runc_deploy_path, err := StripCurrentFromFile(deploy_path)
		if err != nil {
			slog.Warn(fmt.Sprintf("strip %s failed with error:%v", deploy_path, err))
			return driverMap, driverDstList
		}
		os.Chmod(runc_deploy_path, 0755)
		defer func() {
			os.Remove(runc_deploy_path)
		}()
		cmd = fmt.Sprintf(common.UserNameReplace("%s -r %s  >> %s", true), runc_deploy_path, rootPath, inputFile)
	}
	slog.Info(fmt.Sprintf("get cmd:%s", cmd))

	command := exec.Command("/bin/bash", "-c", cmd)
	// apply env for generate mount map
	command.Env = spec.Process.Env

	_, err := command.Output()
	if err != nil {
		slog.Warn(fmt.Sprintf("Fail to exec command: %s,err: %v", command, err))
		return driverMap, driverDstList
	}

	file, err := os.Open(inputFile)
	if err != nil {
		slog.Warn("fail to open file", "path", inputFile)
		return driverMap, driverDstList
	}

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		line := scanner.Text()
		vals := strings.Split(line, " ")
		if len(vals) == 2 {
			driverMap[vals[0]] = vals[1]
			driverDstList = append(driverDstList, vals[0])
		} else if len(vals) > 2 && vals[2] == "2" {
			envMap[vals[0]] = vals[1]
		}
	}
	if len(envMap) > 0 {
		err := r.prepareDeployEnv(envMap, spec)
		if err != nil {
			// slog.Error("fail to import deploy env", "map", envMap)
			slog.Error(fmt.Sprintf("failed to import deploy env map:%v with error:%v", envMap, err))
		}
	}

	slog.Debug("generateMountMap", "driver map:", driverMap, "env map:", envMap)
	return driverMap, driverDstList
}

func setUserNameFromSpecEnv(envs []string) {
	for _, s := range envs {
		p := strings.SplitN(s, "=", 2)
		if len(p) != 2 {
			log.Panicln("environment error")
		}
		if p[0] == common.UserNameEnvName {
			common.UserName = p[1]
		}
	}
}

func (r NvidiaContainerRuntime) prepareDriverOnlyMounts(spec *specs.Spec) error {
	if spec.Linux == nil {
		spec.Linux = &specs.Linux{}
	}
	if spec.Linux.Resources == nil {
		spec.Linux.Resources = &specs.LinuxResources{}
	}

	driverMap, driverDstList := r.generateMountMap(spec)
	//排序，使得目录可以先于文件挂载
	sort.Slice(driverDstList, func(i, j int) bool {
		return len(driverDstList[i]) < len(driverDstList[j])
	})
	slog.Debug(fmt.Sprintf("driverDstList:%v", driverDstList))

	for _, des := range driverDstList {
		// for des, src := range driverMap {
		src, ok := driverMap[des]
		slog.Debug(fmt.Sprintf("src:%s dst:%s", src, des))
		if !ok {
			slog.Warn("des not found in driverMap")
		}
		if src == "" {
			continue
		}

		fi, err := os.Stat(src)
		if err != nil {
			return fmt.Errorf("failed to get file mode: %s, %w", src, err)
		}
		if fi.Mode()&fs.ModeDevice == fs.ModeDevice {
			device, err := pkg.DeviceFromPath(src)
			if err != nil {
				return fmt.Errorf("failed to get device file: %s, %w", src, err)
			}
			device.Path = des
			spec.Linux.Devices = append(spec.Linux.Devices, *device)
			spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
				Type:   device.Type,
				Allow:  true,
				Major:  &device.Major,
				Minor:  &device.Minor,
				Access: "rwm",
			})
		} else {
			spec.Mounts = append(spec.Mounts, specs.Mount{
				Destination: des,
				Type:        "bind",
				Source:      src,
				Options: []string{
					"rbind",
					"rprivate",
					"ro",
				},
			})
			err := ensureDir(src)
			if err != nil {
				return fmt.Errorf("failed to ensure mounts,src:%s,err:%v", src, err)
			}
		}
	}

	//enable vgpu support for rendering
	if libraEnabled, procStr := libraEnabled(spec.Process.Env); libraEnabled {
		sandboxID := uuid.New().String()
		if _, ok := spec.Annotations["io.kubernetes.cri.sandbox-id"]; ok {
			sandboxID = spec.Annotations["io.kubernetes.cri.sandbox-id"]
		}

		slog.Info(fmt.Sprintf("libra enabled with procName:%s and sandboxID:%s", procStr, sandboxID))

		archDirList := []string{"/opt/orion/orion_runtime/gpu/vulkan/current", "/opt/orion/orion_runtime/gpu/opengl/current"}
		libraWhiteListFile := "whitelist.txt"

		//开关： 用overlayfs还是直接写在节点上。 默认用overlay的方式进行挂载
		whiteListOnNode := false
		cfg, err := common.LoadOrionConfig()
		if err == nil && cfg.LibraNodeEnable == 1 {
			whiteListOnNode = true
		}
		slog.Debug(fmt.Sprintf("get cfg.LibraNodeEnable:%d and whiteListOnNode:%v", cfg.LibraNodeEnable, whiteListOnNode))

		for _, archDir := range archDirList {
			slog.Debug(fmt.Sprintf("handle libraDir:%s", archDir))
			//需要确定节点上相关arch目录存在，否则无意义
			info, err := os.Stat(archDir)
			if err != nil {
				if os.IsNotExist(err) {
					continue
				}
				slog.Warn(fmt.Sprintf("stat dir:%s failed with error:%v", archDir, err))
				continue
			}
			if !info.IsDir() {
				slog.Warn(fmt.Sprintf("arch directory:%s is not dir", archDir))
				continue
			}

			product := "orion"

			//渲染白名单文件挂载目录谷固定
			dstDir := "/etc/libra"
			oldWhitelistPath := filepath.Join(archDir, libraWhiteListFile)
			if whiteListOnNode {
				slog.Debug(fmt.Sprintf("get oldWhitelistPath:%s", oldWhitelistPath))
				err = handleWhiteListOnNode(oldWhitelistPath, procStr)
				if err != nil {
					slog.Warn(fmt.Sprintf("rewrite whiteList file failed with error:%v", err))
					return err
				}

				dst := filepath.Join(dstDir, libraWhiteListFile)

				slog.Debug(fmt.Sprintf("src:%s dst:%s", oldWhitelistPath, dst))

				spec.Mounts = append(spec.Mounts, specs.Mount{
					Destination: dst,
					Type:        "bind",
					Source:      oldWhitelistPath,
					Options: []string{
						"rbind",
						"rprivate",
						"ro",
					},
				})
			} else {
				slog.Debug("do overlay logic")
				//use overlay to do mount operation
				overlayDir := fmt.Sprintf("/opt/%s/containers/%s", product, sandboxID)
				lowDir := archDir
				upperDir := filepath.Join(overlayDir, "upper")
				workDir := filepath.Join(overlayDir, "work")
				for _, dir := range []string{upperDir, workDir} {
					if err := os.MkdirAll(dir, 0755); err != nil {
						return fmt.Errorf("mkdir %s failed: %w", dir, err)
					}
				}
				slog.Debug(fmt.Sprintf("get overlayDir:%s lowDir:%s upperdir:%s workdir:%s", overlayDir, lowDir, upperDir, workDir))

				newWhiteListPath := filepath.Join(upperDir, libraWhiteListFile)
				slog.Debug(fmt.Sprintf("get oldWhitelistPath:%s newWhiteListPath:%s", oldWhitelistPath, newWhiteListPath))
				err := handleWhiteListOverlay(oldWhitelistPath, newWhiteListPath, procStr)
				if err != nil {
					slog.Warn(fmt.Sprintf("rewrite whiteList file failed with error:%v", err))
					return err
				}

				overlayOpts := []string{
					fmt.Sprintf("lowerdir=%s", lowDir),
					fmt.Sprintf("upperdir=%s", upperDir),
					fmt.Sprintf("workdir=%s", workDir),
				}
				spec.Mounts = append(spec.Mounts, specs.Mount{
					Destination: dstDir,
					Type:        "overlay",
					Source:      "overlay",
					Options:     overlayOpts,
				})

				break
			}

		}
	}

	return nil
}

func libraEnabled(envs []string) (bool, string) {
	enabled := false
	procName := ""
	for _, env := range envs {
		key, curVal := handleEnvString(env)
		if key == "LIBRA_PROCESS" && curVal != "" {
			enabled = true
			procName = curVal
		}
	}
	return enabled, procName
}

func handleWhiteListOverlay(fileA, fileB, processStr string) error {
	dirB := filepath.Dir(fileB)
	if err := os.MkdirAll(dirB, 0755); err != nil {
		return fmt.Errorf("create dir failed: %w", err)
	}

	file, err := os.OpenFile(fileB, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	if srcFile, err := os.OpenFile(fileA, os.O_RDONLY|os.O_CREATE, 0644); err == nil {

		defer srcFile.Close()

		if _, err := io.Copy(file, srcFile); err != nil {
			return fmt.Errorf("io copy failed: %w", err)
		}

		procList := strings.Split(processStr, ",")
		slog.Debug(fmt.Sprintf("get processStr:%s and  procList:%v", processStr, procList))
		for _, process := range procList {
			if process == "" {
				continue
			}

			found := false

			if _, err := srcFile.Seek(0, io.SeekStart); err != nil {
				slog.Warn(fmt.Sprintf("seek to start for file:%s failed with error:%v", fileA, err))
			}

			scanner := bufio.NewScanner(srcFile)
			for scanner.Scan() {
				if strings.TrimSpace(scanner.Text()) == process {
					slog.Debug(fmt.Sprintf("process:%s already  exist", process))
					found = true
					break
				}
			}
			if err := scanner.Err(); err != nil {
				return fmt.Errorf("scan file failed: %w", err)
			}
			if !found {
				if _, err := file.WriteString(process + "\n"); err != nil {
					return fmt.Errorf("write string into file:%s failed: %w", fileB, err)
				}
			}
		}
	} else {
		return fmt.Errorf("open file:%s failed: %w", fileA, err)
	}

	return nil
}

func handleWhiteListOnNode(filePath, processStr string) error {
	dir := filepath.Dir(filePath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("create dir failed: %w", err)
	}
	file, err := os.OpenFile(filePath, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return err
	}
	defer file.Close()

	procList := strings.Split(processStr, ",")
	for _, process := range procList {
		if process == "" {
			continue
		}

		found := false

		if _, err := file.Seek(0, io.SeekStart); err != nil {
			slog.Warn(fmt.Sprintf("seek to start for file:%s failed with error:%v", filePath, err))
		}

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			if strings.TrimSpace(scanner.Text()) == process {
				slog.Debug(fmt.Sprintf("process:%s already  exist", process))
				found = true
				break
			}
		}
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("scan file failed: %w", err)
		}

		if !found {
			if _, err := file.WriteString(process + "\n"); err != nil {
				return fmt.Errorf("write string into file:%s failed: %w", filePath, err)
			}
		}
	}
	return nil
}

// ensure dir creates dir if it does not exist
func ensureDir(dir string) error {
	_, err := os.Stat(dir)
	if os.IsNotExist(err) {
		err1 := os.MkdirAll(dir, 0755)
		return err1
	}
	return err
}

func Clone(a, b interface{}) error {
	buff := new(bytes.Buffer)
	enc := gob.NewEncoder(buff)
	dec := gob.NewDecoder(buff)
	if err := enc.Encode(a); err != nil {
		return err
	}
	if err := dec.Decode(b); err != nil {
		return err
	}
	return nil
}

func isBundleFlag(arg string) bool {
	if !strings.HasPrefix(arg, "-") {
		return false
	}

	trimmed := strings.TrimLeft(arg, "-")
	return trimmed == "b" || trimmed == "bundle"
}

// Add some Nvidia native processing logic
func (r NvidiaContainerRuntime) AddNVIDIAToolkitOperation(spec *specs.Spec) error {

	handler := gpu.NewGpuDeviceHandler(spec.Process.Env)

	err := handler.Apply(spec)
	if err != nil {
		return err
	}

	return nil
}
