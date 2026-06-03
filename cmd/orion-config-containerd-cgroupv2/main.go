// cmd/orion-revise-containerd-cgroup2/main.go
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const configPath = "/etc/containerd/config.toml"

func getenvDefault(key, def string) string {
	v := os.Getenv(key)
	if v == "" {
		return def
	}
	return v
}

func envBool(key string, def bool) bool {
	v := strings.ToLower(os.Getenv(key))
	if v == "" {
		return def
	}
	return v == "true" || v == "1" || v == "t"
}

func addKey(m map[string]any, keys ...string) map[string]any {
	p := m
	for _, k := range keys {
		if _, ok := p[k]; !ok {
			p[k] = map[string]any{}
		}
		next, ok := p[k].(map[string]any)
		if !ok {
			next = map[string]any{}
			p[k] = next
		}
		p = next
	}
	return p
}

func detectConfigVersion(cfg map[string]any) int {
	v, ok := cfg["version"]
	if !ok {
		return 1
	}
	switch vv := v.(type) {
	case int64:
		return int(vv)
	case int:
		return vv
	default:
		return 1
	}
}

func overrideByEnv(ver int) int {
	ev := os.Getenv("CONTAINERD_CONFIG_VERSION")
	switch ev {
	case "1":
		return 1
	case "2":
		return 2
	case "3":
		return 3
	case "":
		return ver
	default:
		fmt.Println("invalid containerd config version", ev)
		return ver
	}
}

func modify(cfg map[string]any, configVersion int) {
	binInstallDir := getenvDefault("INSTALL_BIN_DIR", "/usr/bin")
	runtimePath := fmt.Sprintf("%s/orion-container-runtime", binInstallDir)
	disableDefaultRuntime := os.Getenv("INSTALL_DISABLE_DEFAULT_RUNTIME")
	if disableDefaultRuntime == "" {
		disableDefaultRuntime = "false"
	}
	fmt.Println("config orion-container-runtime bin files to directory:", binInstallDir)
	fmt.Println("runtimePath:", runtimePath)
	fmt.Println("disableDefaultRuntime:", disableDefaultRuntime)

	// plugins."io.containerd.runc.v2"
	runcV2 := addKey(cfg, "plugins", "io.containerd.runc.v2")
	runcV2["shim"] = "containerd-shim"
	runcV2["runtime"] = runtimePath
	runcV2["runtime_root"] = ""
	runcV2["no_shim"] = false
	runcV2["shim_debug"] = false

	useCgroups := envBool("USE_CGROUPS", false)
	fmt.Println("do config with config version:", configVersion)

	if configVersion == 3 {
		runtimes := addKey(cfg, "plugins", "io.containerd.cri.v1.runtime", "containerd", "runtimes")
		containerd := addKey(cfg, "plugins", "io.containerd.cri.v1.runtime", "containerd")

		if disableDefaultRuntime == "false" {
			containerd["default_runtime_name"] = "orion"
		}

		orion := addKey(runtimes, "orion")
		orion["runtime_type"] = "io.containerd.runc.v2"
		orion["runtime_engine"] = ""
		orion["runtime_root"] = ""
		orion["privileged_without_host_devices"] = false
		orion["base_runtime_spec"] = ""

		options := addKey(orion, "options")
		options["BinaryName"] = runtimePath
		options["SystemdCgroup"] = !useCgroups
		options["BinaryName"] = runtimePath

	} else if configVersion == 2 {
		runtimes := addKey(cfg, "plugins", "io.containerd.grpc.v1.cri", "containerd", "runtimes")
		containerd := addKey(cfg, "plugins", "io.containerd.grpc.v1.cri", "containerd")

		if disableDefaultRuntime == "false" {
			containerd["default_runtime_name"] = "orion"
		}

		orion := addKey(runtimes, "orion")
		orion["runtime_type"] = "io.containerd.runc.v2"
		orion["runtime_engine"] = ""
		orion["runtime_root"] = ""
		orion["privileged_without_host_devices"] = false
		orion["base_runtime_spec"] = ""

		options := addKey(orion, "options")
		options["BinaryName"] = runtimePath
		options["SystemdCgroup"] = !useCgroups
		options["BinaryName"] = runtimePath

	} else {
		defaultRuntime := addKey(cfg, "plugins", "cri", "containerd", "default_runtime")
		defaultRuntime["privileged_without_host_devices"] = false
		defaultRuntime["runtime_engine"] = ""
		defaultRuntime["runtime_root"] = ""
		defaultRuntime["runtime_type"] = "io.containerd.runc.v2"

		defOpts := addKey(defaultRuntime, "options")

		if disableDefaultRuntime == "false" {
			defOpts["Runtime"] = runtimePath
		}

		orion := addKey(cfg, "plugins", "cri", "containerd", "runtimes", "orion")
		orion["privileged_without_host_devices"] = false
		orion["runtime_engine"] = ""
		orion["runtime_root"] = ""
		orion["runtime_type"] = "io.containerd.runc.v2"

		opts := addKey(orion, "options")
		opts["Runtime"] = runtimePath
		opts["SystemdCgroup"] = !useCgroups
	}
}

func restore(cfg map[string]any, configVersion int, def string) {
	if configVersion == 2 {
		containerd := addKey(cfg, "plugins", "io.containerd.grpc.v1.cri", "containerd")
		containerd["default_runtime_name"] = def

		orion := addKey(cfg, "plugins", "io.containerd.grpc.v1.cri", "containerd", "runtimes", "orion")
		orion["options"] = map[string]any{}
	} else {
		// TODO: keep behavior identical to python (noop)
	}
}

func main() {
	action := "modify"
	restoreDefault := "default"

	if len(os.Args) > 1 {
		action = os.Args[1]
		if action != "modify" && action != "restore" {
			fmt.Println(action, "not supported")
			os.Exit(1)
		}
		if action == "restore" && len(os.Args) == 3 {
			restoreDefault = os.Args[2]
		}
	}

	raw, err := os.ReadFile(configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to read", configPath, ":", err)
		os.Exit(1)
	}

	var cfg map[string]any
	if err := toml.Unmarshal(raw, &cfg); err != nil {
		fmt.Fprintln(os.Stderr, "failed to parse toml:", err)
		os.Exit(1)
	}

	oldRaw := make([]byte, len(raw))
	copy(oldRaw, raw)

	configVersion := detectConfigVersion(cfg)
	configVersion = overrideByEnv(configVersion)

	if action == "modify" {
		modify(cfg, configVersion)
	} else {
		restore(cfg, configVersion, restoreDefault)
	}

	newRaw, err := toml.Marshal(cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to marshal toml:", err)
		os.Exit(1)
	}

	if string(newRaw) == string(oldRaw) {
		fmt.Println("no changes, skip writing")
		return
	}

	tmp := configPath + ".orion.raw"
	if err := os.WriteFile(tmp, newRaw, 0644); err != nil {
		fmt.Fprintln(os.Stderr, "failed to write temp file:", err)
		os.Exit(1)
	}

	if err := os.Rename(tmp, configPath); err != nil {
		fmt.Fprintln(os.Stderr, "failed to replace config:", err)
		os.Exit(1)
	}
}
