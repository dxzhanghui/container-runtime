package gpu

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/NVIDIA/orion-container-runtime/pkg"
	"github.com/NVIDIA/orion-container-runtime/pkg/common"
	"github.com/opencontainers/runtime-spec/specs-go"
)

const (
	EnvNvidiaVisibleDevices     = "NVIDIA_VISIBLE_DEVICES"
	EnvNvidiaDriverCapabilities = "NVIDIA_DRIVER_CAPABILITIES"
	EnvOrionDriverCapabilities  = "ORION_DRIVER_CAPABILITIES"

	// PrestartHook is the name of the OCI "prestart" hook.
	PrestartHook = "prestart"
	// CreateRuntimeHook is the name of the OCI "createRuntime" hook.
	CreateRuntimeHook = "createRuntime"
	// CreateContainerHook is the name of the OCI "createContainer" hook.
	CreateContainerHook = "createContainer"
	// StartContainerHook is the name of the OCI "startContainer" hook.
	StartContainerHook = "startContainer"
	// PoststartHook is the name of the OCI "poststart" hook.
	PoststartHook = "poststart"
	// PoststopHook is the name of the OCI "poststop" hook.
	PoststopHook = "poststop"
)

type DeviceHandler struct {
	deviceType         string
	visibleDevices     VisibleDevices
	requireGraphics    bool
	nvidiaCTKPath      string
	xorgsMounts        []string
	xorgsDriverVersion string
	// mountRelativeTo string
}

// DeviceNode represents a device node that needs to be added to the OCI spec.
type DeviceNode struct {
	Path        string       `json:"path"`
	HostPath    string       `json:"hostPath,omitempty"`
	Type        string       `json:"type,omitempty"`
	Major       int64        `json:"major,omitempty"`
	Minor       int64        `json:"minor,omitempty"`
	FileMode    *os.FileMode `json:"fileMode,omitempty"`
	Permissions string       `json:"permissions,omitempty"`
	UID         *uint32      `json:"uid,omitempty"`
	GID         *uint32      `json:"gid,omitempty"`
}

// func (d DeviceNode) fillMissingInfo() error {
// 	if d.HostPath == "" {
// 		d.HostPath = d.Path
// 	}

// 	if d.Type != "" && (d.Major != 0 || d.Type == "p") {
// 		return nil
// 	}

// 	hostDev, err := pkg.DeviceFromPath(d.Path)
// 	if err != nil {
// 		return fmt.Errorf("failed to stat CDI host device %q: %w", d.HostPath, err)
// 	}

// 	if d.Type == "" {
// 		d.Type = string(hostDev.Type)
// 	} else {
// 		if d.Type != string(hostDev.Type) {
// 			return fmt.Errorf("CDI device (%q, %q), host type mismatch (%s, %s)",
// 				d.Path, d.HostPath, d.Type, string(hostDev.Type))
// 		}
// 	}
// 	if d.Major == 0 && d.Type != "p" {
// 		d.Major = hostDev.Major
// 		d.Minor = hostDev.Minor
// 	}

// 	return nil
// }

// Mount represents a mount that needs to be added to the OCI spec.
type Mount struct {
	HostPath      string   `json:"hostPath"`
	ContainerPath string   `json:"containerPath"`
	Options       []string `json:"options,omitempty"`
	Type          string   `json:"type,omitempty"`
}

// Hook represents a hook that needs to be added to the OCI spec.
type Hook struct {
	HookName string   `json:"hookName"`
	Path     string   `json:"path"`
	Args     []string `json:"args,omitempty"`
	Env      []string `json:"env,omitempty"`
	Timeout  *int     `json:"timeout,omitempty"`
}

// ToOCI returns the opencontainers runtime Spec Hook for this Hook.
func (h *Hook) ToOCI() specs.Hook {
	return specs.Hook{
		Path:    h.Path,
		Args:    h.Args,
		Env:     h.Env,
		Timeout: h.Timeout,
	}
}

func NewGpuDeviceHandler(envs []string) *DeviceHandler {

	visibleEnvVar := getLatestEnvVars(envs, EnvNvidiaVisibleDevices)
	slog.Debug(fmt.Sprintf("get visible env var:%s:%s", EnvNvidiaVisibleDevices, visibleEnvVar))
	requireGraphics := requireGraphicsBinds(envs)
	slog.Info(fmt.Sprintf("requireGraphics:%v", requireGraphics))

	return &DeviceHandler{
		deviceType:      "GPU",
		visibleDevices:  NewVisibleDevices(visibleEnvVar),
		requireGraphics: requireGraphics,
		nvidiaCTKPath:   common.NvidiaCTKPath,
	}
}

func (d *DeviceHandler) Mounts() ([]Mount, error) {
	moutList := make([]Mount, 0)

	if d.requireGraphics {

		uniqueMounts := make(map[string]Mount)

		//for drm mounts
		//search grachics related files
		var searchRoots = []string{
			"/etc",
			"/usr/share",
		}
		var targetFiles = []string{
			"glvnd/egl_vendor.d/10_nvidia.json",
			"vulkan/icd.d/nvidia_icd.json",
			"vulkan/implicit_layer.d/nvidia_layers.json",
			"egl/egl_external_platform.d/15_nvidia_gbm.json",
			"egl/egl_external_platform.d/10_nvidia_wayland.json",
			"X11/xorg.conf.d/10-nvidia.conf", // xorgs file
		}

		searchedFiles := searchFiles(searchRoots, targetFiles)
		for _, p := range searchedFiles {
			if _, ok := uniqueMounts[p]; ok {
				slog.Debug(fmt.Sprintf("Skipping duplicate mount %v", p))
				continue
			}

			slog.Info(fmt.Sprintf("Selecting %v", p))
			uniqueMounts[p] = Mount{
				HostPath:      p,
				ContainerPath: p,
				Options: []string{
					"ro",
					"nosuid",
					"nodev",
					"bind",
				},
			}

		}

		//for xorgs mounts
		var xorgLibcudaSearchRoots = []string{
			"/usr/lib64",
			"/usr/lib/x86_64-linux-gnu",
			"/usr/lib/aarch64-linux-gnu",
			"/usr/lib/x86_64-linux-gnu/nvidia/current",
			"/usr/lib/aarch64-linux-gnu/nvidia/current",
		}

		xorgLibcudaSearchedFiles := searchFilesWithPattern(xorgLibcudaSearchRoots, "libcuda.so.*.*")
		slog.Info(fmt.Sprintf("get xorgs libcuda files:%v", xorgLibcudaSearchedFiles))

		if len(xorgLibcudaSearchedFiles) >= 1 {
			libcudaPath := xorgLibcudaSearchedFiles[0]
			version := strings.TrimPrefix(filepath.Base(libcudaPath), "libcuda.so.")
			libRoot := filepath.Dir(libcudaPath)
			var libCudaRoot = []string{
				libRoot,
				"/usr/lib/x86_64-linux-gnu",
			}
			var libCudaTargetsFiles = []string{
				"nvidia/xorg/nvidia_drv.so",
				fmt.Sprintf("nvidia/xorg/libglxserver_nvidia.so.%s", version),
			}

			libCudaMountsFiles := searchFiles(libCudaRoot, libCudaTargetsFiles)
			d.xorgsMounts = libCudaMountsFiles
			d.xorgsDriverVersion = version
			for _, p := range libCudaMountsFiles {
				if _, ok := uniqueMounts[p]; ok {
					slog.Debug(fmt.Sprintf("Skipping duplicate mount %v", p))
					continue
				}

				slog.Info(fmt.Sprintf("Selecting %v", p))
				uniqueMounts[p] = Mount{
					HostPath:      p,
					ContainerPath: p,
					Options: []string{
						"ro",
						"nosuid",
						"nodev",
						"bind",
					},
				}

			}
		}

		for _, m := range uniqueMounts {
			moutList = append(moutList, m)
		}
	}

	return moutList, nil
}
func (d *DeviceHandler) Devices() ([]DeviceNode, error) {
	deviceNodeList := make([]DeviceNode, 0)
	if d.requireGraphics {
		drmDevieList, err := getDrmDevices(d.visibleDevices)
		if err != nil {
			return deviceNodeList, fmt.Errorf("gpu handler get devices failed with error:%V", err)
		}
		for _, devPath := range drmDevieList {
			deviceNodeList = append(deviceNodeList, DeviceNode{
				Path:     devPath,
				HostPath: devPath,
			})
		}
	}

	return deviceNodeList, nil
}

func (d *DeviceHandler) Hooks(devices []DeviceNode) ([]Hook, error) {
	hookList := make([]Hook, 0)

	if d.requireGraphics {
		//drm hooks
		links, err := d.getSpecificLinkArgs(devices)
		slog.Debug(fmt.Sprintf("get all links:%v", links))
		if err != nil {
			return nil, fmt.Errorf("failed to determine specific links:%v", err)
		}
		if len(links) >= 1 {

			var args []string
			for _, l := range links {
				args = append(args, "--link", l)
			}

			hook := createNvidiaCTKHook(d.nvidiaCTKPath, "create-symlinks", args...)
			slog.Debug(fmt.Sprintf("get nvidia ctk hook:%v", hook))
			hookList = append(hookList, hook)
		}

		//xorgs hooks
		var target string
		for _, p := range d.xorgsMounts {
			filename := filepath.Base(p)
			if filename == "libglxserver_nvidia.so."+d.xorgsDriverVersion {
				target = p
				break
			}
		}

		if target != "" {
			link := strings.TrimSuffix(target, "."+d.xorgsDriverVersion)
			links := []string{fmt.Sprintf("%s::%s", filepath.Base(target), link)}
			var args []string
			for _, l := range links {
				args = append(args, "--link", l)
			}
			hook := createNvidiaCTKHook(d.nvidiaCTKPath, "create-symlinks", args...)
			slog.Debug(fmt.Sprintf("get nvidia ctk hook:%v", hook))
			hookList = append(hookList, hook)
		}

	}

	return hookList, nil
}

func (d *DeviceHandler) getSpecificLinkArgs(devices []DeviceNode) ([]string, error) {
	selectedDevices := make(map[string]bool)
	for _, d := range devices {
		selectedDevices[filepath.Base(d.HostPath)] = true
	}

	slog.Debug(fmt.Sprintf("getSpecificLinkArgs get selectedDevices:%v", selectedDevices))

	pciPattern := "/dev/dri/by-path/pci-*-*"
	matches, err := filepath.Glob(pciPattern)
	if err != nil {
		slog.Warn(fmt.Sprintf("getSpecificLinkArgs search pci files failed with error:%v", err))
		return nil, nil
	}
	slog.Debug(fmt.Sprintf("getSpecificLinkArgs get all matched files:%v", matches))

	var links []string
	for _, c := range matches {
		device, err := os.Readlink(c)
		slog.Debug(fmt.Sprintf("getSpecificLinkArgs get readLink result:%s : %s\n", c, device))
		if err != nil {
			slog.Warn(fmt.Sprintf("Failed to evaluate symlink %v; ignoring", c))
			continue
		}

		if selectedDevices[filepath.Base(device)] {
			slog.Debug(fmt.Sprintf("adding device symlink %v -> %v", c, device))
			links = append(links, fmt.Sprintf("%v::%v", device, c))
		}
	}
	return links, nil
}

// CreateNvidiaCTKHook creates a hook which invokes the NVIDIA Container CLI hook subcommand.
func createNvidiaCTKHook(nvidiaCTKPath string, hookName string, additionalArgs ...string) Hook {
	return Hook{
		HookName: CreateContainerHook,
		Path:     nvidiaCTKPath,
		Args:     append([]string{filepath.Base(nvidiaCTKPath), "create-symlinks"}, additionalArgs...),
	}
}

// func (d *DeviceHandler) relativeTo(path string) string {
// 	if d.mountRelativeTo == "/" {
// 		return path
// 	}

// 	return strings.TrimPrefix(path, d.mountRelativeTo)
// }

func (d *DeviceHandler) Apply(spec *specs.Spec) error {

	// device mounts
	deviceNodeList, err := d.Devices()
	if err != nil {
		return err
	}

	slog.Debug(fmt.Sprintf("gpu Apply get deviceNodes:%v", deviceNodeList))
	slog.Info("Devices")
	for _, d := range deviceNodeList {
		slog.Info(fmt.Sprintf("Injecting :%s", d.HostPath))
		device, err := pkg.DeviceFromPath(d.HostPath)
		if err != nil {
			slog.Warn(fmt.Sprintf("Injecting %s failed with error:%v", d.HostPath, err))
			continue
		}

		spec.Linux.Devices = append(spec.Linux.Devices, *device)
		spec.Linux.Resources.Devices = append(spec.Linux.Resources.Devices, specs.LinuxDeviceCgroup{
			Type:   device.Type,
			Allow:  true,
			Major:  &device.Major,
			Minor:  &device.Minor,
			Access: "rwm",
		})

	}

	// driver & file mounts
	slog.Info("Mounts")
	mountList, err := d.Mounts()
	if err != nil {
		return err
	}
	slog.Debug(fmt.Sprintf("gpu Apply get mountList:%v", mountList))

	for _, m := range mountList {
		slog.Info(fmt.Sprintf("Mounting %s at %s", m.HostPath, m.ContainerPath))
		if m.HostPath == "" || m.ContainerPath == "" {
			slog.Info(fmt.Sprintf("get hostPath:%s and containerPath:%s", m.HostPath, m.ContainerPath))
			continue
		}

		spec.Mounts = append(spec.Mounts, specs.Mount{
			Destination: m.ContainerPath,
			Type:        "bind",
			Source:      m.HostPath,
			Options: []string{
				"rbind",
				"rslave",
				"ro",
			},
		})

	}

	// Add hooks
	slog.Info("Hooks")
	hooks, err := d.Hooks(deviceNodeList)
	if err != nil {
		return err
	}

	for _, h := range hooks {
		slog.Info(fmt.Sprintf("Injecting %s %v", h.HookName, h.Args))
		switch h.HookName {
		case PrestartHook:
			// specgen.AddPreStartHook(h.ToOCI())
		case PoststartHook:
			// specgen.AddPostStartHook(h.ToOCI())
		case PoststopHook:
			// specgen.AddPostStopHook(h.ToOCI())
			// TODO: Maybe runtime-tools/generate should be updated with these...
		case CreateRuntimeHook:
			// ensureOCIHooks(spec)
			// spec.Hooks.CreateRuntime = append(spec.Hooks.CreateRuntime, h.ToOCI())
		case CreateContainerHook:
			// ensureOCIHooks(spec)
			spec.Hooks.CreateContainer = append(spec.Hooks.CreateContainer, h.ToOCI())
			slog.Debug(fmt.Sprintf("get spec createcontainer hooks:%v\n", spec.Hooks.CreateContainer))
		case StartContainerHook:
			// ensureOCIHooks(spec)
			spec.Hooks.StartContainer = append(spec.Hooks.StartContainer, h.ToOCI())
			slog.Debug(fmt.Sprintf("get spec startcontainer hooks:%v\n", spec.Hooks.StartContainer))

		default:
			return fmt.Errorf("unknown hook name %q", h.HookName)
		}
	}

	slog.Info("Nvidia mounts")
	config, err := common.LoadOrionConfig()
	if err != nil {
		return err
	}
	mounts := config.NvidiaMount
	for _, mount := range mounts {
		slog.Info(fmt.Sprintf("Nvidia mounting %s at %s", mount.Source, mount.Destination))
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
		// err = ensureDir(mount.Source)
		// if err != nil {
		// 	return fmt.Errorf("failed to ensure mounts,src:%s,err:%v", mount.Source, err)
		// }
	}

	return nil
}

func getLatestEnvVars(envs []string, e string) string {
	ret := ""
	for _, env := range envs {
		key, curVal := handleEnvString(env)
		if key == e {
			ret = curVal
		}
	}
	return ret
}

func handleEnvString(env string) (string, string) {
	keyVal := strings.Split(env, "=")
	return keyVal[0], strings.Join(keyVal[1:], "=")
}

func requireGraphicsBinds(envs []string) bool {
	visibleEnvVar := getLatestEnvVars(envs, EnvNvidiaVisibleDevices)
	slog.Debug(fmt.Sprintf("get nvidia visible env var:%s:%s", EnvNvidiaVisibleDevices, visibleEnvVar))
	if visibleEnvVar == "" {
		return false
	}

	//if no devices mounted, no graphics devices to be mounted
	requested := make(map[string]bool)
	for _, d := range strings.Split(visibleEnvVar, ",") {
		trimmed := strings.TrimSpace(d)
		if len(trimmed) == 0 {
			continue
		}
		requested[trimmed] = true
	}
	if requested["void"] || requested["none"] {
		return false
	}

	nvidiaCapabilitiesEnvVar := getLatestEnvVars(envs, EnvNvidiaDriverCapabilities)
	slog.Debug(fmt.Sprintf("get nvidia capabilities env var:%s:%s", EnvNvidiaDriverCapabilities, nvidiaCapabilitiesEnvVar))
	nvidiaCapabilites := make(DriverCapabilities)
	for _, c := range strings.Split(nvidiaCapabilitiesEnvVar, ",") {
		nvidiaCapabilites[DriverCapability(c)] = true
	}

	orionCapabilitiesEnvVar := getLatestEnvVars(envs, EnvOrionDriverCapabilities)
	slog.Debug(fmt.Sprintf("get orion capabilities env var:%s:%s", EnvOrionDriverCapabilities, orionCapabilitiesEnvVar))
	orionCapabilites := make(DriverCapabilities)
	for _, c := range strings.Split(orionCapabilitiesEnvVar, ",") {
		orionCapabilites[DriverCapability(c)] = true
	}

	if nvidiaCapabilites.Any(DriverCapabilityGraphics, DriverCapabilityDisplay) || orionCapabilites.Any(DriverCapabilityGraphics, DriverCapabilityDisplay) {
		return true
	}

	return false
}
