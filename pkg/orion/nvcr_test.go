/*
# Copyright (c) 2021, NVIDIA CORPORATION.  All rights reserved.
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
*/

package orion

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/opencontainers/runtime-spec/specs-go"
	"github.com/stretchr/testify/require"

	"github.com/NVIDIA/orion-container-runtime/pkg/oci"
)

const (
	nvidiaHook = "orion-container-runtime-hook"
)

func TestAddNvidiaHook(t *testing.T) {
	shim := NvidiaContainerRuntime{}

	testCases := []struct {
		spec         *specs.Spec
		errorPrefix  string
		shouldNotAdd bool
	}{
		{
			spec: &specs.Spec{},
		},
		{
			spec: &specs.Spec{
				Hooks: &specs.Hooks{},
			},
		},
		{
			spec: &specs.Spec{
				Hooks: &specs.Hooks{
					Prestart: []specs.Hook{{
						Path: "some-hook",
					}},
				},
			},
		},
		{
			spec: &specs.Spec{
				Hooks: &specs.Hooks{
					Prestart: []specs.Hook{{
						Path: "nvidia-container-runtime-hook",
					}},
				},
			},
			shouldNotAdd: true,
		},
	}

	for i, tc := range testCases {
		var numPrestartHooks int
		if tc.spec.Hooks != nil {
			numPrestartHooks = len(tc.spec.Hooks.Prestart)
		}

		err := shim.AddNVIDIAHook(tc.spec)

		if tc.errorPrefix == "" {
			require.NoErrorf(t, err, "%d: %v", i, tc)
		} else {
			require.Truef(t, strings.HasPrefix(err.Error(), tc.errorPrefix), "%d: %v", i, tc)

			require.NotNilf(t, tc.spec.Hooks, "%d: %v", i, tc)
			require.Equalf(t, 1, NvidiaHookCount(tc.spec.Hooks), "%d: %v", i, tc)

			if tc.shouldNotAdd {
				require.Equal(t, numPrestartHooks+1, len(tc.spec.Hooks.Poststart), "%d: %v", i, tc)
			} else {
				require.Equal(t, numPrestartHooks+1, len(tc.spec.Hooks.Poststart), "%d: %v", i, tc)

				nvidiaHook := tc.spec.Hooks.Poststart[len(tc.spec.Hooks.Poststart)-1]

				// TODO: This assumes that the hook has been set up in the makefile
				expectedPath := "/usr/bin/nvidia-container-runtime-hook"
				require.Equalf(t, expectedPath, nvidiaHook.Path, "%d: %v", i, tc)
				require.Equalf(t, []string{expectedPath, "prestart"}, nvidiaHook.Args, "%d: %v", i, tc)
				require.Emptyf(t, nvidiaHook.Env, "%d: %v", i, tc)
				require.Nilf(t, nvidiaHook.Timeout, "%d: %v", i, tc)
			}
		}
	}
}

func TestNvidiaContainerRuntime(t *testing.T) {
	testCases := []struct {
		shim         NvidiaContainerRuntime
		shouldModify bool
		args         []string
		modifyError  error
		writeError   error
	}{
		{
			shim:         NvidiaContainerRuntime{},
			shouldModify: false,
		},
		{
			shim:         NvidiaContainerRuntime{},
			args:         []string{"create"},
			shouldModify: true,
		},
		{
			shim:         NvidiaContainerRuntime{},
			args:         []string{"--bundle=create"},
			shouldModify: false,
		},
		{
			shim:         NvidiaContainerRuntime{},
			args:         []string{"--bundle", "create"},
			shouldModify: false,
		},
		{
			shim:         NvidiaContainerRuntime{},
			args:         []string{"create"},
			shouldModify: true,
		},
		{
			shim:         NvidiaContainerRuntime{},
			args:         []string{"create"},
			modifyError:  fmt.Errorf("error modifying"),
			shouldModify: true,
		},
		{
			shim:         NvidiaContainerRuntime{},
			args:         []string{"create"},
			writeError:   fmt.Errorf("error writing"),
			shouldModify: true,
		},
	}

	for i, tc := range testCases {
		spec := &specs.Spec{}
		ociMock := oci.NewMockSpec(spec, tc.writeError, tc.modifyError)

		require.Equal(t, tc.shouldModify, tc.shim.modificationRequired(tc.args), "%d: %v", i, tc)

		tc.shim.ociSpec = ociMock
		tc.shim.runtime = &MockShim{}

		err := tc.shim.Exec(tc.args)
		if tc.modifyError != nil || tc.writeError != nil {
			require.Error(t, err, "%d: %v", i, tc)
		} else {
			require.NoError(t, err, "%d: %v", i, tc)
		}

		if tc.shouldModify {
			require.Equal(t, 1, ociMock.MockModify.Callcount, "%d: %v", i, tc)
			require.Equal(t, 1, NvidiaHookCount(spec.Hooks), "%d: %v", i, tc)
		} else {
			require.Equal(t, 0, ociMock.MockModify.Callcount, "%d: %v", i, tc)
			require.Nil(t, spec.Hooks, "%d: %v", i, tc)
		}

		writeExpected := tc.shouldModify && tc.modifyError == nil
		if writeExpected {
			require.Equal(t, 1, ociMock.MockFlush.Callcount, "%d: %v", i, tc)
		} else {
			require.Equal(t, 0, ociMock.MockFlush.Callcount, "%d: %v", i, tc)
		}
	}
}

type MockShim struct {
	called      bool
	args        []string
	returnError error
}

func (m *MockShim) Exec(args []string) error {
	m.called = true
	m.args = args
	return m.returnError
}

func Test_renderConfEnv(t *testing.T) {
	type args struct {
		confEnv map[string]string
		envs    []string
	}
	tests := []struct {
		name string
		args args
		want map[string]string
	}{
		// TODO: Add test cases.
		{
			name: "Path",
			args: args{
				confEnv: map[string]string{
					"Path": "/usr/lib/orion:$Path",
				},
				envs: []string{"Path=/usr/bin"},
			},
			want: map[string]string{
				"Path": "/usr/lib/orion:/usr/bin",
			},
		},
		{
			name: "Path1",
			args: args{
				confEnv: map[string]string{
					"Path": "/usr/lib/orion:$Path:$Path1",
				},
				envs: []string{"Path=/usr/bin", "Path1=/usr/local/bin"},
			},
			want: map[string]string{
				"Path": "/usr/lib/orion:/usr/bin:/usr/local/bin",
			},
		},
		{
			name: "Path2",
			args: args{
				confEnv: map[string]string{
					"Path": "/usr/lib/orion:$Path:$Path1",
				},
				envs: []string{"Path=/usr/bin"},
			},
			want: map[string]string{
				"Path": "/usr/lib/orion:/usr/bin:",
			},
		},
		{
			name: "Path3",
			args: args{
				confEnv: map[string]string{
					"Path": "/usr/lib/orion:$Path:${Path1}",
				},
				envs: []string{"Path=/usr/bin"},
			},
			want: map[string]string{
				"Path": "/usr/lib/orion:/usr/bin:",
			},
		},
		{
			name: "Path4",
			args: args{
				confEnv: map[string]string{
					"Path": "${Path}:${GEMINI_CA_CERT}",
				},
				envs: []string{"Path=/usr/bin", "GEMINI_CA_CERT=aaa=bbbbbb"},
			},
			want: map[string]string{
				"Path": "/usr/bin:aaa=bbbbbb",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := renderConfEnv(tt.args.confEnv, tt.args.envs); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("renderConfEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_orionEnabled(t *testing.T) {
	type args struct {
		envs []string
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		// TODO: Add test cases.
		{
			args: args{
				envs: []string{"ORION_DEVICE_ENABLE=1"},
			},
			want: true,
		},
		{
			args: args{
				envs: []string{"ORION_DEVICE_ENABLE=2"},
			},
			want: true,
		},
		{
			args: args{
				envs: []string{"ORION_DEVICE_ENABLE=3"},
			},
			want: true,
		},
		{
			args: args{
				envs: []string{"ORION_DEVICE_ENABLE=0"},
			},
			want: false,
		},
		{
			args: args{
				envs: []string{"ORION_DEVICE_ENABLE1=1"},
			},
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := orionEnabled(tt.args.envs); got != tt.want {
				t.Errorf("orionEnabled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_prepareArchEnv(t *testing.T) {
	type args struct {
		spec *specs.Spec
	}
	var (
		tests = []struct {
			name string
			args args
		}{
			// TODO: Add test cases.
			{
				name: "1",
				args: args{
					spec: &specs.Spec{
						Process: &specs.Process{Env: []string{
							"ORION_PROTOCOL=cuda",
							"LD_LIBRARY_PATH=/usr/bin",
						}}}},
			},
			{
				name: "2",
				args: args{
					spec: &specs.Spec{
						Process: &specs.Process{Env: []string{
							"ORION_PROTOCOL=cuda,opengl",
							"LD_LIBRARY_PATH=/usr/bin",
						}}}},
			},
			{
				name: "3",
				args: args{
					spec: &specs.Spec{
						Process: &specs.Process{Env: []string{
							"ORION_PROTOCOL=cuda,opengl",
						}}}},
			},
			{
				name: "4",
				args: args{
					spec: &specs.Spec{
						Process: &specs.Process{Env: []string{}}}},
			},
			{
				name: "5",
				args: args{
					spec: &specs.Spec{
						Process: &specs.Process{Env: []string{
							"LD_LIBRARY_PATH=/usr/bin",
						}}}},
			},
			{
				name: "6",
				args: args{
					spec: &specs.Spec{
						Process: &specs.Process{Env: []string{
							"ORION_PROTOCOL=xxx",
							"LD_LIBRARY_PATH=/usr/bin",
						}}}},
			},
		}
	)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			prepareArchEnv(tt.args.spec)
			switch tt.name {
			case "1":
				assert.Equal(t, "/opt/orion/orion_runtime/lib:/usr/bin", findLDValue(tt.args.spec.Process.Env))
			case "2":
				assert.Equal(t, "/opt/orion/orion_runtime/lib:/usr/bin", findLDValue(tt.args.spec.Process.Env))
			case "3":
				assert.Equal(t, "/opt/orion/orion_runtime/lib", findLDValue(tt.args.spec.Process.Env))
			case "4":
				assert.Equal(t, "/opt/orion/orion_runtime/lib", findLDValue(tt.args.spec.Process.Env))
			case "5":
				assert.Equal(t, "/opt/orion/orion_runtime/lib:/usr/bin", findLDValue(tt.args.spec.Process.Env))
			}

		})
	}
}

func findLDValue(envs []string) string {
	for _, env := range envs {
		k, v := handleEnvString(env)
		if k == "LD_LIBRARY_PATH" {
			return v
		}
	}
	return ""
}

// Return number of valid NVIDIA prestart hooks in runtime spec
func NvidiaHookCount(hooks *specs.Hooks) int {
	prestartHooks := hooks.Prestart
	count := 0

	for _, hook := range prestartHooks {
		if strings.Contains(hook.Path, nvidiaHook) {
			count++
		}
	}
	return count
}

func Test_addEnv(t *testing.T) {
	type args struct {
		add  map[string]string
		envs []string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		// TODO: Add test cases.
		{
			args: args{
				add:  map[string]string{"aaa": "bbb"},
				envs: nil,
			},
			want: []string{"aaa=bbb"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := addEnv(tt.args.add, tt.args.envs); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("addEnv() = %v, want %v", got, tt.want)
			}
		})
	}
}
