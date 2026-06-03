package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
)

func getBinInstallDir() string {
	if v := os.Getenv("INSTALL_BIN_DIR"); v != "" {
		return v
	}
	return "/usr/bin"
}

func modify(t map[string]interface{}) {
	binInstallDir := getBinInstallDir()
	disableDefaultRuntime := os.Getenv("INSTALL_DISABLE_DEFAULT_RUNTIME")
	if disableDefaultRuntime == "" {
		disableDefaultRuntime = "false"
	}
	runtimePath := fmt.Sprintf("%s/orion-container-runtime", binInstallDir)
	fmt.Println("config orion-container-runtime bin files to directory:", binInstallDir)
	fmt.Println("runtimePath:", runtimePath)
	fmt.Println("disableDefaultRuntime:", disableDefaultRuntime)

	if disableDefaultRuntime == "false" {
		t["default-runtime"] = "orion"
	}
	// ensure runtimes map
	runtimes, ok := t["runtimes"].(map[string]interface{})
	if !ok || runtimes == nil {
		runtimes = map[string]interface{}{}
		t["runtimes"] = runtimes
	}

	// set orion runtime
	runtimes["orion"] = map[string]interface{}{
		"path":        runtimePath,
		"runtimeArgs": []interface{}{},
	}
}

func restore(t map[string]interface{}, def string) {
	t["default-runtime"] = def
}

func deepCopy(src map[string]interface{}) (map[string]interface{}, error) {
	b, err := json.Marshal(src)
	if err != nil {
		return nil, err
	}
	var dst map[string]interface{}
	if err := json.Unmarshal(b, &dst); err != nil {
		return nil, err
	}
	return dst, nil
}

func main() {
	name := "modify"
	def := "runc"

	if len(os.Args) > 1 {
		name = os.Args[1]
		if name != "modify" && name != "restore" {
			fmt.Printf("%s not supported\n", name)
			os.Exit(1)
		}
		if name == "restore" && len(os.Args) == 3 {
			def = os.Args[2]
		}
	}

	path := "/etc/docker/daemon.json"

	data, err := ioutil.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to read %s: %v\n", path, err)
		os.Exit(1)
	}

	var original map[string]interface{}
	if err := json.Unmarshal(data, &original); err != nil {
		fmt.Fprintf(os.Stderr, "failed to parse %s: %v\n", path, err)
		os.Exit(1)
	}

	// deep copy
	modified, err := deepCopy(original)
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to deep copy json: %v\n", err)
		os.Exit(1)
	}

	// action
	switch name {
	case "modify":
		modify(modified)
	case "restore":
		restore(modified, def)
	}

	// compare
	origBytes, _ := json.Marshal(original)
	modBytes, _ := json.Marshal(modified)
	if string(origBytes) == string(modBytes) {
		fmt.Println("daemon.json unchanged, skip writing")
		return
	}

	// write back
	out, err := json.MarshalIndent(modified, "", " ")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to marshal modified json: %v\n", err)
		os.Exit(1)
	}

	if err := ioutil.WriteFile(path, out, 0644); err != nil {
		fmt.Fprintf(os.Stderr, "failed to write %s: %v\n", path, err)
		os.Exit(1)
	}

	fmt.Println("daemon.json updated")
}
