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
package dl

import (
	"errors"
	"fmt"

	"github.com/opencontainers/runtime-spec/specs-go"
)

var ErrDupMountPath = errors.New("duplicate path in oci spec mount")

func mount(specData *specs.Spec, src, dst, mountType string, options []string) (newSpec *specs.Spec, err error) {
	specMount := specs.Mount{
		Source:      src,
		Destination: dst,
		Type:        mountType,
		Options:     options,
	}

	// check
	for i, mount := range specData.Mounts {
		if mount.Source == src &&
			mount.Destination == dst &&
			mount.Type == mountType {
			specMount.Options = mergeList(mount.Options, specMount.Options)

			specData.Mounts[i] = specMount

			return specData, nil
		}

		if mount.Destination == dst {
			return nil, fmt.Errorf("%s, rewrite mount fail, spec: %+v, src path: %v, dst path: %v, mount type: %v, option: %+v", ErrDupMountPath, mount, src, dst, mountType, options)
		}
	}

	specData.Mounts = append(specData.Mounts, specMount)

	return specData, nil
}

func maskPath(specData *specs.Spec, pathList []string) (newSpec *specs.Spec, err error) {
	if specData.Linux == nil {
		specData.Linux = &specs.Linux{}
	}

	specData.Linux.MaskedPaths = mergeList(specData.Linux.MaskedPaths, pathList)

	return specData, nil
}

func mergeList(origin, add []string) []string {
	exists := make(map[string]struct{})
	for _, path := range origin {
		exists[path] = struct{}{}
	}

	for _, v := range add {
		if _, ok := exists[v]; ok {
			continue
		}

		origin = append(origin, v)
	}

	return origin
}
