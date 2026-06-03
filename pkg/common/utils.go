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
	"path/filepath"
	"strings"
)

var UserName = "ORION"

const (
	UserNameEnvName = "OPT_UNAME"
	OrionUserName   = "ORION"
)

func UserNameReplace(str string, lower bool) string {
	newStr := strings.ToTitle(UserName)
	if lower {
		newStr = strings.ToLower(UserName)
	}
	var old = OrionUserName
	if lower {
		old = strings.ToLower(old)
	}
	return strings.Replace(str, old, newStr, -1)
}

var BundlePath string

func JoinRootPath(A, B string) string {
	if strings.HasPrefix(B, "/") {
		return B
	}
	aCleaned := strings.TrimRight(A, "/")

	bCleaned := strings.TrimLeft(B, "/")

	return filepath.Join(aCleaned, bCleaned)
}
