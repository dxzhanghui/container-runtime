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
package common

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

type DeviceInfo struct {
	Path         string
	Major        int64
	Minor        int64
	MountDevice  bool
	EnableCgroup bool
}

var (
	ErrSDKPathNotExists = errors.New("SDK path not exists")
	ErrDupSDKPath       = errors.New("duplicate SDK path in oci spec mount")
)

const (
	SdkConfigFile     = "/etc/denglin/denglin.conf"
	RunPath           = "/usr/local/bin"
	ModProbeContainer = "dl-modprobe-container"
	ModProbe          = "dl-modprobe"
)

func ParseSDKPath(sdkConfigFile string) (string, error) {
	_, err := os.Stat(sdkConfigFile)
	if err != nil && os.IsNotExist(err) {
		return "", fmt.Errorf("parse sdk path fail, config file %s does not exist, err: %w", sdkConfigFile, err)
	}

	file, err := os.Open(sdkConfigFile)
	if err != nil {
		return "", fmt.Errorf("parse sdk path fail, failed to open denglin sdk configuration file: %s, err: %w", sdkConfigFile, err)
	}
	defer file.Close()

	content, err := ioutil.ReadAll(file)
	if err != nil {
		return "", fmt.Errorf("parse sdk path fail, failed to read denglin sdk configuration file: %s, err: %w", sdkConfigFile, err)
	}

	var sdkPath string

	contentStr := string(content)
	envList := strings.Split(contentStr, "\n")

	for _, ele := range envList {
		ele = strings.TrimSpace(ele)
		if len(ele) < 1 {
			continue
		}

		eleList := strings.SplitN(ele, "=", 2)
		if eleList[0] == "SDK_PATH" {
			sdkPath = eleList[1]
		}
	}

	if sdkPath == "" {
		return "", fmt.Errorf("%s, parse sdk path fail, SDK_PATH not exists in: %s", ErrSDKPathNotExists, sdkConfigFile)
	}

	return sdkPath, nil
}

func MergeEnv(originEnv, addEnv []string) []string {
	addEnvMap := make(map[string][]string, len(addEnv))

	for _, env := range addEnv {
		key, values := getKeyValues(env)
		if key == "" {
			continue
		}

		addEnvMap[key] = values
	}

	updateEnv := make([]string, 0)
	originEnvMap := make(map[string]struct{})

	for _, env := range originEnv {
		key, values := getKeyValues(env)
		if key == "" {
			updateEnv = append(updateEnv, env)
			continue
		}

		originEnvMap[key] = struct{}{}

		addEnv, ok := addEnvMap[key]
		if !ok {
			updateEnv = append(updateEnv, env)
			continue
		}

		existsValueSet := make(map[string]struct{}, len(values))
		for _, value := range values {
			existsValueSet[value] = struct{}{}
		}

		newValueArray := make([]string, 0)

		for _, value := range addEnv {
			if _, ok := existsValueSet[value]; ok {
				continue
			}

			newValueArray = append(newValueArray, value)
		}

		newValueArray = append(newValueArray, values...)

		updateEnv = append(updateEnv, fmt.Sprintf("%s=%s", key, strings.Join(newValueArray, ":")))
	}

	for _, env := range addEnv {
		key, _ := getKeyValues(env)

		if _, ok := originEnvMap[key]; !ok {
			updateEnv = append(updateEnv, env)
			continue
		}
	}

	return updateEnv
}

func getKeyValues(env string) (string, []string) {
	res := strings.SplitN(env, "=", 2)
	if len(res) != 2 {
		return "", []string{}
	}

	key := res[0]
	values := strings.Split(res[1], ":")

	return key, values
}
