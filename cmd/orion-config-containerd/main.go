// cmd/orion-revise-containerd/main.go
package main

import (
	"bytes"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/pelletier/go-toml/v2"
)

const configPath = "/etc/containerd/config.toml"

type ActionFunc func(cfg map[string]any, configVersion int, kwargs map[string]string)

func addKey(cfg map[string]any, keys ...string) map[string]any {
	p := cfg
	for _, key := range keys {
		if _, ok := p[key]; !ok {
			p[key] = map[string]any{}
		}
		child, ok := p[key].(map[string]any)
		if !ok {
			// 如果类型不对，强行覆盖为 map
			child = map[string]any{}
			p[key] = child
		}
		p = child
	}
	return p
}

func getenvBool(name string, def bool) bool {
	v := os.Getenv(name)
	if v == "" {
		return def
	}
	switch strings.ToLower(v) {
	case "true", "1", "t", "yes", "y":
		return true
	case "false", "0", "f", "no", "n":
		return false
	default:
		return def
	}
}

func detectConfigVersion(cfg map[string]any) int {
	// Python 逻辑：
	// config_version = 2
	// if ("version" not in cfg) or (cfg["version"] == 1): -> 1
	// if cfg["version"] == 2: -> 2
	// if cfg["version"] == 3: -> 3

	cv := 2

	v, ok := cfg["version"]
	if !ok {
		cv = 1
	} else {
		switch x := v.(type) {
		case int64:
			if x == 1 {
				cv = 1
			} else if x == 2 {
				cv = 2
			} else if x == 3 {
				cv = 3
			}
		case int:
			if x == 1 {
				cv = 1
			} else if x == 2 {
				cv = 2
			} else if x == 3 {
				cv = 3
			}
		}
	}

	if env := os.Getenv("CONTAINERD_CONFIG_VERSION"); env != "" {
		if iv, err := strconv.Atoi(env); err == nil {
			if iv == 1 || iv == 2 || iv == 3 {
				cv = iv
			} else {
				fmt.Fprintln(os.Stderr, "invalid containerd config version", env)
			}
		}
	}

	return cv
}

func modify(cfg map[string]any, configVersion int, _ map[string]string) {
	binInstallDir := os.Getenv("INSTALL_BIN_DIR")
	if binInstallDir == "" {
		binInstallDir = "/usr/bin"
	}
	disableDefaultRuntime := os.Getenv("INSTALL_DISABLE_DEFAULT_RUNTIME")
	if disableDefaultRuntime == "" {
		disableDefaultRuntime = "false"
	}
	runtimePath := fmt.Sprintf("%s/orion-container-runtime", binInstallDir)
	fmt.Println("config orion-container-runtime bin files to directory:", binInstallDir)
	fmt.Println("runtimePath:", runtimePath)
	fmt.Println("disableDefaultRuntime:", disableDefaultRuntime)

	addKey(cfg, "plugins", "io.containerd.runtime.v1.linux")
	linux := cfg["plugins"].(map[string]any)["io.containerd.runtime.v1.linux"].(map[string]any)

	linux["shim"] = "containerd-shim"
	linux["runtime"] = runtimePath
	linux["runtime_root"] = ""
	linux["no_shim"] = false
	linux["shim_debug"] = false

	useCgroups := getenvBool("USE_CGROUPS", false)
	fmt.Println("do config with config version:", configVersion)

	if configVersion == 3 {
		addKey(cfg, "plugins", "io.containerd.cri.v1.runtime", "containerd", "runtimes")

		cri := cfg["plugins"].(map[string]any)["io.containerd.cri.v1.runtime"].(map[string]any)
		containerd := cri["containerd"].(map[string]any)
		runtimes := containerd["runtimes"].(map[string]any)

		if disableDefaultRuntime == "false" {
			containerd["default_runtime_name"] = "orion"
		}

		orion := map[string]any{}
		orion["runtime_type"] = "io.containerd.runtime.v1.linux"
		orion["runtime_engine"] = ""
		orion["runtime_root"] = ""
		orion["privileged_without_host_devices"] = false
		orion["base_runtime_spec"] = ""
		orion["options"] = map[string]any{
			"SystemdCgroup": !useCgroups,
		}
		orion["options"] = map[string]any{
			"BinaryName": runtimePath,
		}

		runtimes["orion"] = orion

	} else if configVersion == 2 {
		addKey(cfg, "plugins", "io.containerd.grpc.v1.cri", "containerd", "runtimes")

		cri := cfg["plugins"].(map[string]any)["io.containerd.grpc.v1.cri"].(map[string]any)
		containerd := cri["containerd"].(map[string]any)
		runtimes := containerd["runtimes"].(map[string]any)

		if disableDefaultRuntime == "false" {
			containerd["default_runtime_name"] = "orion"
		}

		orion := map[string]any{}
		orion["runtime_type"] = "io.containerd.runtime.v1.linux"
		orion["runtime_engine"] = ""
		orion["runtime_root"] = ""
		orion["privileged_without_host_devices"] = false
		orion["base_runtime_spec"] = ""
		orion["options"] = map[string]any{
			"SystemdCgroup": !useCgroups,
		}
		orion["options"] = map[string]any{
			"BinaryName": runtimePath,
		}

		runtimes["orion"] = orion

	} else {
		addKey(cfg, "plugins", "cri", "containerd", "default_runtime", "options")
		addKey(cfg, "plugins", "cri", "containerd", "runtimes", "orion", "options")

		cri := cfg["plugins"].(map[string]any)["cri"].(map[string]any)
		containerd := cri["containerd"].(map[string]any)

		defrt := containerd["default_runtime"].(map[string]any)
		defrt["privileged_without_host_devices"] = false
		defrt["runtime_engine"] = ""
		defrt["runtime_root"] = ""
		defrt["runtime_type"] = "io.containerd.runtime.v1.linux"

		if disableDefaultRuntime == "false" {
			defrt["options"].(map[string]any)["Runtime"] = runtimePath
		}

		orion := containerd["runtimes"].(map[string]any)["orion"].(map[string]any)
		orion["privileged_without_host_devices"] = false
		orion["runtime_engine"] = ""
		orion["runtime_root"] = ""
		orion["runtime_type"] = "io.containerd.runtime.v1.linux"

		opts := orion["options"].(map[string]any)
		opts["Runtime"] = runtimePath
		opts["SystemdCgroup"] = !useCgroups
	}
}

func restore(cfg map[string]any, configVersion int, kwargs map[string]string) {
	def := kwargs["default"]
	if def == "" {
		def = "default"
	}

	if configVersion == 2 {
		cri := cfg["plugins"].(map[string]any)["io.containerd.grpc.v1.cri"].(map[string]any)
		containerd := cri["containerd"].(map[string]any)
		containerd["default_runtime_name"] = def
	} else {
		// TODO: 与 Python 行为保持一致
	}
}

func deepEqualTOML(a, b []byte) bool {
	// 忽略格式差异，只比较解析后的结构
	var ma, mb any
	if err := toml.Unmarshal(a, &ma); err != nil {
		return false
	}
	if err := toml.Unmarshal(b, &mb); err != nil {
		return false
	}
	return fmt.Sprintf("%#v", ma) == fmt.Sprintf("%#v", mb)
}

func main() {
	actionName := "modify"
	kwargs := map[string]string{}

	if len(os.Args) > 1 {
		actionName = os.Args[1]
		if actionName != "modify" && actionName != "restore" {
			fmt.Fprintln(os.Stderr, actionName, "not supported")
			os.Exit(1)
		}
		if actionName == "restore" && len(os.Args) == 3 {
			kwargs["default"] = os.Args[2]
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

	var action ActionFunc
	if actionName == "modify" {
		action = modify
	} else {
		action = restore
	}

	action(cfg, configVersion, kwargs)

	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	enc.SetIndentTables(true)
	if err := enc.Encode(cfg); err != nil {
		fmt.Fprintln(os.Stderr, "failed to encode toml:", err)
		os.Exit(1)
	}

	newRaw := buf.Bytes()

	if deepEqualTOML(oldRaw, newRaw) {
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
