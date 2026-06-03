/*
Copyright 2023 BaiLian.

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

package orion

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	osexec "os/exec"
	"path/filepath"
	"reflect"
	"time"

	"github.com/davecgh/go-spew/spew"
	"github.com/opencontainers/runtime-spec/specs-go"
	oci "github.com/opencontainers/runtime-spec/specs-go"
	"github.com/pmezard/go-difflib/difflib"
	"github.com/sirupsen/logrus"
)

const (
	DefaultPrecreateHooksPath = "/etc/orion/precreate"
	ociSpecFileName           = "config.json"
)

// Warning: precreate hooks may alter 'config' in place.
func runPrecreateHooks(ctx context.Context, bundlePath string) error {
	hooks, err := readDir(DefaultPrecreateHooksPath)
	if err != nil {
		return err
	}

	spec, err := getOCISpecByBundlePath(bundlePath)
	if err != nil {
		return fmt.Errorf("failed to get spec(precreate hook): %w", err)
	}

	hookErr, err := RuntimeConfigFilter(ctx, hooks, spec, DefaultPostKillTimeout, bundlePath)
	if err != nil {
		if hookErr != nil && !errors.Is(hookErr, err) {
			err = fmt.Errorf("precreate hook error: %w, error: %s", hookErr, err)
		}
		return err
	}

	if err := flushOCISpec(bundlePath, spec); err != nil {
		return err
	}

	return nil
}

func readDir(path string) ([]specs.Hook, error) {
	files, err := os.ReadDir(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			slog.Warn(fmt.Sprintf("%s directory does not exist", path))
			return nil, nil
		}
		return nil, err
	}
	var hooks []specs.Hook
	for _, file := range files {
		hooks = append(hooks, newPrecreateHook(filepath.Join(path, file.Name())))
	}
	return hooks, nil
}

func newPrecreateHook(path string) specs.Hook {
	return specs.Hook{
		Path: path,
		Args: []string{path, "precreate"},
	}
}

func flushOCISpec(bundlePath string, ociSpec *specs.Spec) error {
	ociPath, err := getOCISpecFilePath(bundlePath)
	if err != nil {
		return fmt.Errorf("failed to getting OCI specification file path: %v", err)
	}
	specFile, err := os.Create(ociPath)
	if err != nil {
		return fmt.Errorf("error opening OCI specification file: %v", err)
	}
	defer specFile.Close()

	encoder := json.NewEncoder(specFile)
	err = encoder.Encode(ociSpec)
	if err != nil {
		return fmt.Errorf("error writing OCI specification to file: %v", err)
	}

	return nil
}

// bundle directory or the current working directory if not specified.
func getOCISpecFilePath(bundleDir string) (string, error) {
	if bundleDir == "" {
		workingDirectory, err := os.Getwd()
		if err != nil {
			return "", fmt.Errorf("error getting working directory: %v", err)
		}
		bundleDir = workingDirectory
	}
	OCISpecFilePath := filepath.Join(bundleDir, ociSpecFileName)
	return OCISpecFilePath, nil
}

func getOCISpecByBundlePath(bundlePath string) (*oci.Spec, error) {
	ociSpecFilePath, _ := getOCISpecFilePath(bundlePath)
	specFile, err := os.Open(ociSpecFilePath)
	if err != nil {
		return nil, fmt.Errorf("error opening OCI specification file: %v", err)
	}
	defer specFile.Close()
	decoder := json.NewDecoder(specFile)
	var spec oci.Spec
	err = decoder.Decode(&spec)
	if err != nil {
		return nil, fmt.Errorf("error reading OCI specification from file: %v", err)
	}
	return &spec, nil
}

var spewConfig = spew.ConfigState{
	Indent:                  " ",
	DisablePointerAddresses: true,
	DisableCapacities:       true,
	SortKeys:                true,
}

// RuntimeConfigFilter calls a series of hooks.  But instead of
// passing container state on their standard input,
// RuntimeConfigFilter passes the proposed runtime configuration (and
// reads back a possibly-altered form from their standard output).
func RuntimeConfigFilter(ctx context.Context, hooks []specs.Hook, config *specs.Spec, postKillTimeout time.Duration, dir string) (hookErr, err error) {
	data, err := json.Marshal(config)
	if err != nil {
		return nil, err
	}
	for i, hook := range hooks {
		hook := hook
		var stdout bytes.Buffer
		hookErr, err = Run(ctx, &hook, data, &stdout, nil, postKillTimeout, dir)
		if err != nil {
			return hookErr, err
		}

		data = stdout.Bytes()
		var newConfig specs.Spec
		err = json.Unmarshal(data, &newConfig)
		if err != nil {
			return nil, fmt.Errorf("unmarshal output from config-filter hook %d: %w", i, err)
		}

		if !reflect.DeepEqual(config, &newConfig) {
			oldConfig := spewConfig.Sdump(config)
			newConfig := spewConfig.Sdump(&newConfig)
			diff, err := difflib.GetUnifiedDiffString(difflib.UnifiedDiff{
				A:        difflib.SplitLines(oldConfig),
				B:        difflib.SplitLines(newConfig),
				FromFile: "Old",
				FromDate: "",
				ToFile:   "New",
				ToDate:   "",
				Context:  1,
			})
			if err == nil {
				slog.Debug(fmt.Sprintf("precreate hook %d made configuration changes:\n%s", i, diff))
			} else {
				slog.Warn(fmt.Sprintf("precreate hook %d made configuration changes, but we could not compute a diff: %v", i, err))
			}
		}

		*config = newConfig
	}

	return nil, nil
}

// DefaultPostKillTimeout is the recommended default post-kill timeout.
const DefaultPostKillTimeout = time.Duration(10) * time.Second

// Run executes the hook and waits for it to complete or for the
// context or hook-specified timeout to expire.
func Run(ctx context.Context, hook *specs.Hook, state []byte, stdout io.Writer, stderr io.Writer, postKillTimeout time.Duration, dir string) (hookErr, err error) {
	cmd := osexec.Cmd{
		Path:   hook.Path,
		Args:   hook.Args,
		Env:    hook.Env,
		Stdin:  bytes.NewReader(state),
		Stdout: stdout,
		Stderr: stderr,
		Dir:    dir,
	}
	if cmd.Env == nil {
		cmd.Env = []string{}
	}

	if hook.Timeout != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(*hook.Timeout)*time.Second)
		defer cancel()
	}

	err = cmd.Start()
	if err != nil {
		return err, err
	}
	exit := make(chan error, 1)
	go func() {
		err := cmd.Wait()
		if err != nil {
			err = fmt.Errorf("executing %v: %w", cmd.Args, err)
		}
		exit <- err
	}()

	select {
	case err = <-exit:
		return err, err
	case <-ctx.Done():
		if err := cmd.Process.Kill(); err != nil {
			logrus.Errorf("Failed to kill pid %v", cmd.Process)
		}
		timer := time.NewTimer(postKillTimeout)
		defer timer.Stop()
		select {
		case <-timer.C:
			err = fmt.Errorf("failed to reap process within %s of the kill signal", postKillTimeout)
		case err = <-exit:
		}
		return err, ctx.Err()
	}
}
