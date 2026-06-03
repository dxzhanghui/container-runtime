package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/NVIDIA/orion-container-runtime/pkg/common"
)

const (
	configOverride = "XDG_CONFIG_HOME"
	configFilePath = "nvidia-container-runtime/config.toml"
)

var (
	Version   string
	Branch    string
	BuildNo   string
	BuildTime string
)

var (
	configDir = "/etc/"
)

func init() {
	cfg, err := common.LoadOrionConfig()
	if err != nil {
		fmt.Fprintf(os.Stderr, fmt.Sprintf("Error load config %v", err))
		os.Exit(1)
		//log.Fatal(fmt.Sprintf("Error load config %v", err))
	}
	if cfg.OrionLogFile != "" {
		common.LogFile = cfg.OrionLogFile
	}
	if cfg.OrionLogLevel != "" {
		common.LogLevel = cfg.OrionLogLevel
	}
	if err := common.SetLogger(); err != nil {
		log.Fatal(fmt.Sprintf("Error set logger %v", err))
	}
	if cfg.NvidiaCTKPath != "" {
		common.NvidiaCTKPath = cfg.NvidiaCTKPath
		common.OrionHookPath = cfg.NvidiaCTKPath
	}

	if cfg.BinInstallDirectory != "" {
		hookPath := filepath.Join(cfg.BinInstallDirectory, "orion-container-runtime-hook")
		slog.Debug(fmt.Sprintf("orion hook path:%s", hookPath))
		common.NvidiaCTKPath = hookPath
		common.OrionHookPath = hookPath
	}
}

func main() {
	if len(os.Args) > 0 {
		for _, args := range os.Args {
			if args == "-v" || args == "--version" {
				fmt.Println("Orion Container Runtime")
				fmt.Println("Version:" + Version)
				fmt.Println("Branch:" + Branch)
				fmt.Println("BuildNo:" + BuildNo)
				fmt.Println("BuildTime:" + BuildTime)
				break
			}
		}
	}

	err := run(os.Args)
	if err != nil {
		slog.Error("Error running", "args", os.Args, "error", err)
		os.Exit(1)
	}
}

// run is an entry point that allows for idiomatic handling of errors
// when calling from the main function.
func run(argv []string) (err error) {
	r, err := newRuntime(argv)
	if err != nil {
		return fmt.Errorf("error creating runtime: %v", err)
	}

	slog.Debug("Running", "cmd", argv[0])
	return r.Exec(argv)
}
