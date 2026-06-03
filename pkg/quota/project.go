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

package quota

import (
	"fmt"
	"math"
)

var projidFileLock = "/etc/orion_projid.lock"
var startID = 10001
var maxID = math.MaxInt
var badProjID = "10000"

func GetProjID(quota FileSystemQuota) (string, error) {
	projIDs, err := quota.GetProjectIDs()
	if err != nil {
		return badProjID, fmt.Errorf("failed to get project ids: %w", err)
	}

	for i := startID; i < maxID; i++ {
		if _, ok := projIDs[i]; ok {
			continue
		}
		return fmt.Sprintf("%d", i), nil
	}
	return badProjID, fmt.Errorf("projIDs has been exhausted: %d", len(projIDs))
}
