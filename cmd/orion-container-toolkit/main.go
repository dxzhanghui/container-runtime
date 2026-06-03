package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strconv"
	"strings"
	"syscall"

	"github.com/opencontainers/runtime-spec/specs-go"

	"github.com/NVIDIA/orion-container-runtime/pkg/common"
	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/npu"
	"github.com/NVIDIA/orion-container-runtime/pkg/orion"
	"github.com/NVIDIA/orion-container-runtime/pkg/quota"
	"github.com/spf13/pflag"
)

var (
	debugflag  = pflag.Bool("debug", false, "enable debug output")
	configflag = pflag.String("config", "", "configuration file")

	defaultPATH = []string{"/usr/local/sbin", "/usr/local/bin", "/usr/sbin", "/usr/bin", "/sbin", "/bin"}
	Version     string
	Branch      string
	BuildNo     string
	BuildTime   string
)

type HookAction string

const (
	CUDA_DRIVER_STATE_FILE                 = "/proc/driver/nvidia/version"
	ENV_RESTORE_FLAG_FILE                  = "/etc/profile.d/orion.sh"
	ENV_RESTORE_FLAG_DIR                   = "/etc/profile.d"
	ENV_RESTORE_FLAG_FILE_ORION            = "/orion_env.flag"
	OrionConfigPath                        = "/etc/orion/orion_runtime.json"
	PrestartAction              HookAction = "prestart"
	PoststopAction              HookAction = "poststop"
	PrecreateAction             HookAction = "precreate"
)

func getPATH(config CLIConfig) string {
	dirs := filepath.SplitList(os.Getenv("PATH"))
	// directories from the hook environment have higher precedence
	dirs = append(dirs, defaultPATH...)

	if config.Root != nil {
		rootDirs := []string{}
		for _, dir := range dirs {
			rootDirs = append(rootDirs, filepath.Join(*config.Root, dir))
		}
		// directories with the root prefix have higher precedence
		dirs = append(rootDirs, dirs...)
	}
	return strings.Join(dirs, ":")
}

func getCLIPath(config CLIConfig) string {
	if config.Path != nil {
		return *config.Path
	}

	if err := os.Setenv("PATH", getPATH(config)); err != nil {
		log.Panicln("couldn't set PATH variable:", err)
	}

	path, err := exec.LookPath("nvidia-container-cli")
	if err != nil {
		slog.Warn(fmt.Sprintf("couldn't find binary nvidia-container-cli in:%s with error:%v", os.Getenv("PATH"), err))
		// log.Panicln("couldn't find binary nvidia-container-cli in", os.Getenv("PATH"), ":", err)
		binInstallDir := common.GetBinInstallDirectory()
		cliPath := filepath.Join(binInstallDir, "nvidia-container-cli")

		if binInstallDir != "" && common.FileExists(cliPath) {
			path = cliPath
		} else {
			slog.Warn(fmt.Sprintf("couldn't find binary nvidia-container-cli in:%s  and cliPath:%s", os.Getenv("PATH"), cliPath))
			log.Panicln("couldn't find binary nvidia-container-cli in", os.Getenv("PATH"), ":", err)
		}

	}
	return path
}

// getRootfsPath returns an absolute path. We don't need to resolve symlinks for now.
func getRootfsPath(config containerConfig) string {
	rootfs, err := filepath.Abs(config.Rootfs)
	if err != nil {
		log.Panicln(err)
	}
	return rootfs
}

func doNvidiaPrestart(hook HookConfig, container *containerConfig) error {
	slog.Info(fmt.Sprintf("container (pid:%d) is an nvidia container,calling libnvidia-container", container.Pid))
	if container.Nvidia == nil {
		return nil
	}
	rootfs := getRootfsPath(*container)

	cli := hook.NvidiaContainerCLI
	nvidia := container.Nvidia
	args := []string{getCLIPath(cli)}
	if cli.Root != nil {
		args = append(args, fmt.Sprintf("--root=%s", *cli.Root))
	}
	if cli.LoadKmods {
		args = append(args, "--load-kmods")
	}
	if cli.NoPivot {
		args = append(args, "--no-pivot")
	}
	if *debugflag {
		args = append(args, "--debug=/dev/stderr")
	} else if cli.Debug != nil {
		args = append(args, fmt.Sprintf("--debug=%s", *cli.Debug))
	}
	if cli.Ldcache != nil {
		args = append(args, fmt.Sprintf("--ldcache=%s", *cli.Ldcache))
	}
	if cli.User != nil {
		args = append(args, fmt.Sprintf("--user=%s", *cli.User))
	}
	args = append(args, "configure")

	if cli.Ldconfig != nil {
		args = append(args, fmt.Sprintf("--ldconfig=%s", *cli.Ldconfig))
	}
	if cli.NoCgroups {
		args = append(args, "--no-cgroups")
	}
	if len(nvidia.Devices) > 0 {
		args = append(args, fmt.Sprintf("--device=%s", nvidia.Devices))
	}
	if len(nvidia.MigConfigDevices) > 0 {
		args = append(args, fmt.Sprintf("--mig-config=%s", nvidia.MigConfigDevices))
	}
	if len(nvidia.MigMonitorDevices) > 0 {
		args = append(args, fmt.Sprintf("--mig-monitor=%s", nvidia.MigMonitorDevices))
	}

	for _, cap := range strings.Split(nvidia.DriverCapabilities, ",") {
		if len(cap) == 0 {
			break
		}
		args = append(args, capabilityToCLI(cap))
	}

	if !hook.DisableRequire && !nvidia.DisableRequire {
		for _, req := range nvidia.Requirements {
			args = append(args, fmt.Sprintf("--require=%s", req))
		}
	}

	args = append(args, fmt.Sprintf("--pid=%s", strconv.FormatUint(uint64(container.Pid), 10)))
	args = append(args, rootfs)

	env := append(os.Environ(), cli.Environment...)
	slog.Info("doNvidiaPrestart", "args", args)
	return syscall.Exec(args[0], args, env)
}

func ensureCommonBashProfile(rootfs string) error {
	_, err := os.Stat(filepath.Join(rootfs, "/root/.bashrc"))
	if os.IsNotExist(err) {
		_, err = os.Create(filepath.Join(rootfs, "/root/.bashrc"))
		if err != nil {
			return err
		}

		os.Chown(filepath.Join(rootfs, "/root/.bashrc"), 0, 0)
	}
	files, err := ioutil.ReadDir(filepath.Join(rootfs, "/home/"))
	if err != nil {
		return err
	}
	for _, curfile := range files {
		if curfile.IsDir() {
			_, err = os.Stat(filepath.Join(rootfs, "home", curfile.Name(), ".bashrc"))
			if os.IsNotExist(err) {
				_, err = os.Create(filepath.Join(rootfs, "home", curfile.Name(), ".bashrc"))
				if err != nil {
					return err
				}

				os.Chown(filepath.Join(rootfs, "home", curfile.Name(), ".bashrc"), int(curfile.Sys().(*syscall.Stat_t).Uid), int(curfile.Sys().(*syscall.Stat_t).Gid))
			}
		}
	}
	return nil
}

func doOrionHook(container *containerConfig, action HookAction) error {
	slog.Info(fmt.Sprintf("container (pid:%d) is an orion container,do %s action for orion client", container.Pid, action))
	// load spec
	orionConfig, err := common.LoadOrionConfig()
	if err != nil {
		return fmt.Errorf("failed to load orion config,please check config file %s", OrionConfigPath)
	}
	//restore container env
	if action == PrestartAction {
		// handle env
		err = ensureCommonBashProfile(container.Rootfs)
		if err != nil {
			return fmt.Errorf("failed to ensure bash profile,err:%v", err)
		}

		env := make(map[string]string)
		err = json.Unmarshal(orionConfig.Env, &env)
		if err != nil {
			return fmt.Errorf("failed to get orion env,err:%v", err)
		}

		err = restoreFileEnv(container.Rootfs, container.Env, env)
		if err != nil {
			return fmt.Errorf("failed to restore env,err:%v", err)
		}
	}

	// exec hooks
	hookFile := filepath.Join(common.UserNameReplace(orionConfig.OrionRuntimeDir, true), fmt.Sprintf("hooks/orion_%s_hook", action))
	_, err = os.Stat(hookFile)
	if err != nil {
		return fmt.Errorf("failed to find orion %s hook file %s,err %v, exiting", action, hookFile, err)
	}
	var stdErr strings.Builder
	cmd := exec.Command("/bin/bash", hookFile, container.Rootfs, common.UserNameReplace(orionConfig.OrionRuntimeDir, true), strings.ToLower(common.UserName))
	cmd.Env = getEnvStringList(container.Env)
	cmd.Env = append(cmd.Env, fmt.Sprintf("CONTAINER_PID=%s", strconv.Itoa(container.Pid)))
	cmd.Stderr = &stdErr
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("failed to execute orion-%s-hook,out:%s,err:%v", action, string(out), err)
	}

	slog.Debug(fmt.Sprintf("exec install %s successful,out:%s", hookFile, string(out)))
	slog.Info(fmt.Sprintf("successfully to do %s action for orion client for container,pid: %d", action, container.Pid))
	return nil
}

func restoreFileEnv(rootfs string, envs map[string]string, confEnv map[string]string) error {
	deployEnv := map[string]string{}
	deployEnvJson, deployEnvErr := os.ReadFile(rootfs + "/tmp/.deployEnv.json")
	if deployEnvErr == nil {
		deployEnvErr = json.Unmarshal(deployEnvJson, &deployEnv)
	} else {
		slog.Warn("Failed to read file", "error", deployEnvErr)
	}

	envContent := "\n"
	for key, val := range envs {
		if _, ok := confEnv[key]; ok {
			val = confEnv[key]
		}
		if _, ok := deployEnv[key]; !ok {
			envContent += fmt.Sprintf("export %s=\"%s\"\n", key, strings.ReplaceAll(val, "\"", "\\\""))
		}

	}

	if deployEnvErr == nil {
		for key, val := range deployEnv {
			envContent += fmt.Sprintf("export %s=\"%s:$%s\"\n", key, strings.ReplaceAll(val, "\"", "\\\""), key)
		}
	} else {
		slog.Warn("Failed to unmarshal deployEnv json", "error", deployEnvErr)
	}

	envRestoreFlagDir := filepath.Join(rootfs, common.UserNameReplace(ENV_RESTORE_FLAG_DIR, true))
	slog.Debug(fmt.Sprintf("get env restore flag dir path:%s", envRestoreFlagDir))
	if _, err := os.Stat(envRestoreFlagDir); os.IsNotExist(err) {
		slog.Debug(fmt.Sprintf("env restore dir:%s is not exist", envRestoreFlagDir))
		if err := os.MkdirAll(envRestoreFlagDir, os.ModePerm); err != nil {
			return err
		}
		slog.Debug(fmt.Sprintf("successfully mkdirAll env restore dir:%s ", envRestoreFlagDir))
	}

	err := os.WriteFile(filepath.Join(rootfs, common.UserNameReplace(ENV_RESTORE_FLAG_FILE, true)), []byte(envContent), 0644)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(rootfs, common.UserNameReplace(ENV_RESTORE_FLAG_FILE_ORION, true)), []byte(envContent), 0644)
}

func usage() {
	fmt.Fprintf(os.Stdout, "Usage of %s:\n", os.Args[0])
	pflag.PrintDefaults()
	fmt.Fprintf(os.Stdout, "\nCommands:\n")
	fmt.Fprintf(os.Stdout, "  prestart\n        run the prestart hook\n")
	fmt.Fprintf(os.Stdout, "  poststart\n        no-op\n")
	fmt.Fprintf(os.Stdout, "  poststop\n        no-op\n")
}

var orionLogFilePath = "orion log"

func fault(err error) {
	slog.Error(err.Error())
	if *debugflag {
		log.Printf("%s", debug.Stack())
	}
	fmt.Fprintf(os.Stderr, "%v, please refer to %s for more details", err, orionLogFilePath)
	os.Exit(1)
}

type links []string

func (l *links) String() string {
	return fmt.Sprint(*l)
}

func (l *links) Set(value string) error {
	*l = append(*l, value)
	return nil
}

func (l *links) Type() string {
	return "link"
}

func main() {
	pflag.Usage = usage
	flagBinayVersionA := pflag.Bool("version", false, "Print binary version information.")
	flagBinayVersionB := pflag.BoolP("v", "v", false, "Print binary version information.")
	var linkArgs links
	pflag.Var(&linkArgs, "link", "Specify a specific link to create. The link is specified as target::link")
	pflag.Parse()
	if *flagBinayVersionA || *flagBinayVersionB {
		fmt.Println("Orion Container Toolkit")
		fmt.Println("Version:" + Version)
		fmt.Println("Branch:" + Branch)
		fmt.Println("BuildNo:" + BuildNo)
		fmt.Println("BuildTime:" + BuildTime)
		os.Exit(0)
	}
	args := pflag.Args()
	if len(args) == 0 {
		pflag.Usage()
		os.Exit(2)
	}

	// katahook run in the kata vm and don't print the log
	if args[0] != string(KataHook) {
		//init logger
		cfg, err := common.LoadOrionConfig()
		if err != nil {
			log.Fatalln(fmt.Sprintf("Error load config %v", err))
		}
		if cfg.OrionLogFile != "" {
			common.LogFile = cfg.OrionLogFile
		}
		if cfg.OrionLogLevel != "" {
			common.LogLevel = cfg.OrionLogLevel
		}
		if err := common.SetLogger(); err != nil {
			log.Fatalln(fmt.Sprintf("Error set logger %v", err))
		}
		orionLogFilePath = cfg.OrionLogFile
	}

	switch args[0] {
	case "prestart":
		spec, hook, container := getConfig()
		if err := quota.SetQuotaForContainer(container.ContainerID, spec); err != nil {
			fault(fmt.Errorf("failed set quota: %w", err))
		}
		if enableOrion(container) {
			if err := doOrionHook(&container, PrestartAction); err != nil {
				fault(err)
			}
		} else {
			if cudaDriverInstalled() {
				if err := doNvidiaPrestart(hook, &container); err != nil {
					fault(err)
				}
			}
		}
		os.Exit(0)
	case "poststart":
		os.Exit(0)
	case "poststop":
		_, _, container := getConfig()
		if enableOrion(container) {
			if err := doOrionHook(&container, PoststopAction); err != nil {
				fault(err)
			}
		}
		os.Exit(0)
	case string(PrecreateAction):
		if err := doPrecreate(); err != nil {
			fault(fmt.Errorf("failed to run precreate command: %w", err))
		}
		os.Exit(0)
	case string(KataHook):
		if err := doKataPrestart(); err != nil {
			fault(fmt.Errorf("failed to run katahook command: %w", err))
		}
		os.Exit(0)
	case npu.DestroyAscend:
		if err := doDestroyAscendVDevice(args); err != nil {
			fault(fmt.Errorf("failed to destroy vdevices: %w", err))
		}
		os.Exit(0)
	case npu.UpdateAscendContainerID:
		_, _, container := getConfig()
		if err := doUpdateAscendContainer(args, container); err != nil {
			fault(fmt.Errorf("failed to update containerID: %w", err))
		}
		os.Exit(0)
	case "create-symlinks":
		slog.Debug("enter create container logic")
		slog.Debug(fmt.Sprintf("get args:%v", args))
		_, _, container := getConfig()
		containerRoot := container.Rootfs
		slog.Debug(fmt.Sprintf("get container root:%s", containerRoot))
		slog.Debug(fmt.Sprintf("get linkArgs:%v", linkArgs))
		for _, l := range linkArgs {
			parts := strings.Split(l, "::")
			if len(parts) != 2 {
				slog.Warn(fmt.Sprintf("Invalid link specification %v", l))
				continue
			}
			err := createLink(containerRoot, parts[0], parts[1])
			if err != nil {
				slog.Error(fmt.Sprintf("create-symlinks failed with error:%v", err))
			}
		}

	default:
		pflag.Usage()
		os.Exit(2)
	}
}

func getConfig() (*specs.Spec, HookConfig, containerConfig) {
	stat := getHookState()
	hook := getHookConfig()
	container := getContainerConfig(stat, hook)
	spec := getOCISpec(stat)
	return spec, hook, container
}

func enableOrion(config containerConfig) bool {
	deviceEnable := false
	deviceRawMode := false
	value, ok := config.Env[common.UserNameReplace(orion.EnvNameOrionDeviceEnable, false)]
	if ok && value >= orion.DeviceEnableAuto {
		deviceEnable = true
	}

	raWvalue, rawOk := config.Env[common.UserNameReplace(orion.EnvOrionRawDeviceMode, false)]
	if rawOk && raWvalue >= orion.DeviceEnableAuto {
		deviceRawMode = true
	}

	if deviceEnable && !deviceRawMode {
		return true
	}

	return false
}

// cudaDriverInstalled 判断当前节点上cudaDriver是否安装完成
func cudaDriverInstalled() bool {
	_, err := os.Stat(CUDA_DRIVER_STATE_FILE)
	return err == nil
}

func createLink(containerRoot string, target string, link string) error {
	linkPath := filepath.Join(containerRoot, link)
	wd, _ := os.Getwd()
	slog.Debug(fmt.Sprintf("get wd:%s and linkPath:%s", wd, linkPath))
	err := os.MkdirAll(filepath.Dir(linkPath), 0755)
	if err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}
	slog.Info(fmt.Sprintf("create symlink with tartget:%s and linkPath:%s", target, linkPath))
	err = os.Symlink(target, linkPath)
	if err != nil {
		return fmt.Errorf("failed to create symlink: %v", err)
	}
	return nil
}
