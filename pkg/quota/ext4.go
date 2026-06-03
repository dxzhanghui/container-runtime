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
	"os/exec"
	"strconv"
	"strings"

	"github.com/gocarina/gocsv"
)

var _ FileSystemQuota = (*commandQuota)(nil)

type commandQuota struct {
	mountPoint string
}

func newExt4CommandQuota(mountPoint string) FileSystemQuota {
	return &commandQuota{
		mountPoint,
	}
}

func (c *commandQuota) SetQuota(pid string, blockSoftlimit, blockHardlimit, inodeSoftlimit, inodeHardlimit int) error {
	setquota := fmt.Sprintf("setquota -P %s %d %d %d %d %s", pid, blockSoftlimit, blockHardlimit, inodeSoftlimit, inodeHardlimit, c.mountPoint)
	cmd := exec.Command("bash", "-c", setquota)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run setquota command: %s, %w", setquota, err)
	}
	return nil
}

func (c *commandQuota) SetProjectID(pid string, path string) error {
	chattr := fmt.Sprintf("chattr -p %s %s", pid, path)
	cmd := exec.Command("bash", "-c", chattr)
	out, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("run chattr command: %s, %w, %v", chattr, err, out)
	}

	// set inheritance flag
	chattrP := fmt.Sprintf("chattr -f -R +P %s %s", pid, path)
	cmdP := exec.Command("bash", "-c", chattrP)
	cmdP.Run()

	chattrRp := fmt.Sprintf("chattr -f -R -p %s %s", pid, path)
	cmdRp := exec.Command("bash", "-c", chattrRp)
	cmdRp.Run()
	return nil
}

func (c *commandQuota) ProjectIDExist(pid string) bool {
	quota := fmt.Sprintf("quota -P %s", pid)
	cmd := exec.Command("bash", "-c", quota)
	out, err := cmd.Output()
	if err != nil {
		return false
	}
	return !strings.Contains(string(out), "none")
}

type RepquotaProjectCSV struct {
	Project     string `csv:"Project"`
	BlockStatus string `csv:"BlockStatus"`
	FileStatus  string `csv:"FileStatus"`
}

func (c *commandQuota) GetProjectIDs() (ProjectIDs, error) {
	cmd := exec.Command("bash", "-c", fmt.Sprintf("repquota -P -O csv %s", c.mountPoint))
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to run repquota command: %s", err)
	}

	var projects []RepquotaProjectCSV
	if err := gocsv.UnmarshalBytes(out, &projects); err != nil {
		return nil, fmt.Errorf("failed to unmarshal csv bytes: %s", err)
	}
	projectIDMap := make(ProjectIDs)
	for _, p := range projects {
		pid, err := strconv.ParseInt(strings.Trim(p.Project, "#"), 10, 32)
		if err != nil {
			continue
		}
		projectIDMap[int(pid)] = struct{}{}
	}
	return projectIDMap, nil
}
