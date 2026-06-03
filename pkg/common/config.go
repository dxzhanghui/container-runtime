package common

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
)

const OrionConfigPath = "/etc/orion/orion_runtime.json"

type OrionConfig struct {
	OrionRuntimeDir string `json:"ORION_RUNTIME_DIR"`
	OrionLogFile    string `json:"ORION_LOG_FILE"`
	//是否开启挂载IB模式，公有云使用sriov模式时一律填0（不开启）
	EnableIBMount          int                   `json:"ENABLE_IB_MOUNT"`
	OrionLogLevel          string                `json:"ORION_LOG_LEVEL"`
	Env                    json.RawMessage       `json:"Env"`
	Mounts                 []Mount               `json:"Mnt"`
	NativeMnts             []Mount               `json:"NativeMounts"`
	OrionController        OrionControllerConfig `json:"ORION_CONTROLLER"`
	DevicesPaths           []string              `json:"devicePath,omitempty"`
	NvidiaCTKPath          string                `json:"NVIDIA_CTK_PATH"`
	NvidiaMount            []Mount               `json:"NVIDIA_MOUNT"`
	OrionDcuDeiverPathName string                `json:"ORION_DCU_NAME"`
	XpuType                string                `json:"XpuType,omitempty"`
	LibraNodeEnable        int                   `json:"ENABLE_LIBRA_ON_NODE"`
	BinInstallDirectory    string                `json:"INSTALL_BIN_DIR,omitempty"`
}

type Mount struct {
	Source      string `json:"Src"`
	Destination string `json:"Dest"`
	Mode        string `json:"Mode"`
}

type OrionControllerConfig struct {
	Addr  string `json:"Addr"`
	Token string `json:"Token"`
}

func LoadOrionConfig() (*OrionConfig, error) {
	//ReadFile函数会读取文件的全部内容，并将结果以[]byte类型返回
	data, err := os.ReadFile(OrionConfigPath)
	if err != nil {
		// return default config
		slog.Warn(fmt.Sprintf("read config file:%s failed with error:%v", OrionConfigPath, err))
		return &OrionConfig{
			OrionRuntimeDir: "/opt/orion/orion_runtime/",
			OrionLogFile:    "/var/log/orion_runtime.log",
			Env:             []byte(`{"LD_LIBRARY_PATH": "/opt/orion/orion_runtime/lib:/usr/lib64:/usr/lib:$LD_LIBRARY_PATH","PATH":"$PATH"}`),
			Mounts: []Mount{
				{
					Source:      "/var/tmp/orion/comm",
					Destination: "/var/tmp/orion/comm",
					Mode:        "ro",
				},
				{
					Source:      "/opt/orion/orion_runtime/data/orion-client",
					Destination: "/opt/orion/orion_runtime/data/orion-client",
					Mode:        "ro",
				},
			},
			OrionController: OrionControllerConfig{
				Addr:  "127.0.0.1:32723",
				Token: "",
			},
		}, nil
	}
	config := &OrionConfig{}

	err = json.Unmarshal(data, config)
	if err != nil {
		return nil, err
	}
	return config, nil
}

func GetBinInstallDirectory() string {
	cfg, err := LoadOrionConfig()
	if err != nil {
		slog.Error(fmt.Sprintf("Error load config %v", err))
		os.Exit(1)
	}

	return cfg.BinInstallDirectory
}

func FileExists(filename string) bool {
	_, err := os.Stat(filename)
	return err == nil || errors.Is(err, os.ErrExist)
}

func GetLastProcessEnv(envs []string, target string) (exist bool, val string) {
	exist = false
	val = ""
	for _, env := range envs {
		key, curVal := handleEnvString(env)
		if key == target {
			exist = true
			val = curVal
		}
	}

	return
}

func handleEnvString(env string) (string, string) {
	keyVal := strings.Split(env, "=")
	return keyVal[0], strings.Join(keyVal[1:], "=")
}
