package main

import (
	"fmt"
	"os"

	"github.com/pelletier/go-toml/v2"
)

func reviseCRIO() error {
	path := "/etc/crio/crio.conf"

	raw, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read %s failed: %w", path, err)
	}

	var tree map[string]any
	if err := toml.Unmarshal(raw, &tree); err != nil {
		return fmt.Errorf("parse %s failed: %w", path, err)
	}

	// 快照：用于对比是否真的改了
	originalSnapshot := string(raw)

	binInstallDir := os.Getenv("INSTALL_BIN_DIR")
	if binInstallDir == "" {
		binInstallDir = "/usr/bin"
	}
	runtimePath := fmt.Sprintf("%s/orion-container-runtime", binInstallDir)

	disableDefaultRuntime := os.Getenv("INSTALL_DISABLE_DEFAULT_RUNTIME")
	if disableDefaultRuntime == "" {
		disableDefaultRuntime = "false"
	}

	fmt.Println("config orion-container-runtime bin files to directory:", binInstallDir)
	fmt.Println("runtimePath:", runtimePath)
	fmt.Println("disableDefaultRuntime:", disableDefaultRuntime)

	crioRuntime, ok := tree["crio"].(map[string]any)["runtime"].(map[string]any)
	if !ok {
		return fmt.Errorf("crio.runtime section not found or invalid")
	}

	// if crioRuntime["default_runtime"] == "orion" {
	// 	fmt.Println("default runtime is already orion-runtime, do nothing")
	// 	return nil
	// }

	if disableDefaultRuntime == "false" {
		crioRuntime["default_runtime"] = "orion"
	}
	crioRuntime["conmon_env"] = []string{
		"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin",
	}

	// crio.runtime.runtimes.orion
	runtimes, _ := crioRuntime["runtimes"].(map[string]any)
	if runtimes == nil {
		runtimes = map[string]any{}
		crioRuntime["runtimes"] = runtimes
	}

	orion := map[string]any{
		"runtime_path": runtimePath,
	}
	runtimes["orion"] = orion

	modifiedRaw, err := toml.Marshal(tree)
	if err != nil {
		return fmt.Errorf("marshal toml failed: %w", err)
	}

	modifiedSnapshot := string(modifiedRaw)
	if modifiedSnapshot == originalSnapshot {
		fmt.Println("crio.conf unchanged, skip writing")
		return nil
	}

	if err := os.WriteFile(path, modifiedRaw, 0644); err != nil {
		return fmt.Errorf("write %s failed: %w", path, err)
	}

	fmt.Println("crio.conf updated")
	return nil
}

func main() {
	if err := reviseCRIO(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// package main

// import (
// 	"bytes"
// 	"fmt"
// 	"os"

// 	ini "gopkg.in/ini.v1"
// )

// func dumpConfig(cfg *ini.File) string {
// 	var buf bytes.Buffer
// 	_, _ = cfg.WriteTo(&buf)
// 	return buf.String()
// }

// func reviseCRIO() error {
// 	path := "/etc/crio/crio.conf"

// 	cfg, err := ini.Load(path)
// 	if err != nil {
// 		return fmt.Errorf("load %s failed: %w", path, err)
// 	}
// 	ini.PrettyFormat = true

// 	originalSnapshot := dumpConfig(cfg)

// 	binInstallDir := os.Getenv("INSTALL_BIN_DIR")
// 	if binInstallDir == "" {
// 		binInstallDir = "/usr/bin"
// 	}
// 	runtimePath := fmt.Sprintf("\"%s/orion-container-runtime\"", binInstallDir)
// 	fmt.Println("config orion-container-runtime bin files to directory:", binInstallDir)
// 	fmt.Println("runtimePath:", runtimePath)

// 	sec := cfg.Section("crio.runtime")
// 	if sec.HasKey("default_runtime") && sec.Key("default_runtime").String() == "\"orion\"" {
// 		fmt.Println("default runtime is already orion-runtime,do nothing")
// 		return nil
// 	}

// 	sec.Key("default_runtime").SetValue("\"orion\"")
// 	sec.Key("conmon_env").SetValue(
// 		"[\"PATH=/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin\" ]",
// 	)

// 	rtSec := cfg.Section("crio.runtime.runtimes.orion")
// 	rtSec.Key("runtime_path").SetValue(runtimePath)

// 	modifiedSnapshot := dumpConfig(cfg)
// 	if modifiedSnapshot == originalSnapshot {
// 		fmt.Println("crio.conf unchanged, skip writing")
// 		return nil
// 	}

// 	if err := cfg.SaveTo(path); err != nil {
// 		return fmt.Errorf("write %s failed: %w", path, err)
// 	}

// 	fmt.Println("crio.conf updated")
// 	return nil
// }

// func main() {
// 	if err := reviseCRIO(); err != nil {
// 		fmt.Fprintln(os.Stderr, err)
// 		os.Exit(1)
// 	}
// }
