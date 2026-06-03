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
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/containerd/containerd"
	"github.com/containerd/containerd/containers"
	"github.com/containerd/containerd/namespaces"
	"github.com/containerd/containerd/pkg/cri/annotations"
	"github.com/juju/fslock"
	"github.com/opencontainers/runtime-spec/specs-go"
)

const (
	quotaKey = "GEMINI_QUOTA"

	inodeDefaultLimit = 10000
	inodeRatio        = 64

	upperKey                       = "containerd.io/snapshot/overlay.upperdir"
	KubernetesPodUIDLabel          = "io.kubernetes.pod.uid"
	KubernetesContainerNameLabel   = "io.kubernetes.container.name"
	KubernetesContainerKindLabel   = "io.cri-containerd.kind"
	KubernetesContainerKindSandbox = "sandbox"
	k8sNamespace                   = "k8s.io"

	defaultContainerdSockPath = "/run/containerd/containerd.sock"
)

func SetQuotaForContainer(containerID string, spec *specs.Spec) error {
	if spec.Process == nil {
		return errors.New("process is empty in spec")
	}
	quota, need, err := getContainerQuota(spec.Process.Env)
	if err != nil {
		return fmt.Errorf("can't get container quota: %w", err)
	}
	if !need {
		return nil
	}

	uid, ok := spec.Annotations[annotations.SandboxUID]
	if !ok {
		return errors.New("can't find sandbox uid")
	}

	containerName, ok := spec.Annotations[annotations.ContainerName]
	if !ok {
		return errors.New("can't find container name")
	}

	upperDir, err := getUpperDirFromContainer(uid, containerName)
	if err != nil {
		return fmt.Errorf("can't get UpperDir from containerd client: %w", err)
	}

	mountPoint, err := getMountPointFromPath(upperDir)
	if err != nil {
		return fmt.Errorf("can't get mount point from upperDir: %w, upperDir: %s", err, upperDir)
	}

	fq := newExt4CommandQuota(mountPoint)

	inodeQuota := quota / inodeRatio
	if inodeDefaultLimit > inodeQuota {
		inodeQuota = inodeDefaultLimit
	}

	projectLock := fslock.New(projidFileLock)
	if err := projectLock.LockWithTimeout(30 * time.Second); err != nil {
		return fmt.Errorf("failed to lock projectID: %w", err)
	}
	defer projectLock.Unlock()

	pid, err := GetProjID(fq)
	if err != nil {
		return fmt.Errorf("failed to create project id: %w", err)
	}

	if err := fq.SetQuota(pid, quota, quota, inodeQuota, inodeQuota); err != nil {
		return fmt.Errorf("failed to set quota: %w", err)
	}

	if err := fq.SetProjectID(pid, upperDir); err != nil {
		return fmt.Errorf("failed to set project id to upperdir: %s, %w", upperDir, err)
	}

	emptyDirs := getEmptyDirsFromMounts(uid, spec.Mounts)
	for _, emptyDir := range emptyDirs {
		dir, err := os.Stat(emptyDir)
		if err != nil {
			return fmt.Errorf("failed to read emptyDir: %s, %w", emptyDir, err)
		}
		// 跳过 memory 类型的 emptyDir
		if strings.Contains(fmt.Sprintf("%s", dir.Mode()), "t") {
			continue
		}
		if err := fq.SetProjectID(pid, emptyDir); err != nil {
			return fmt.Errorf("failed to set project id to empryDir: %s, %w", emptyDir, err)
		}
	}

	return nil
}

func getContainerQuota(envs []string) (int, bool, error) {
	for _, env := range envs {
		s := strings.Split(env, "=")
		if len(s) < 2 {
			continue
		}
		key, val := s[0], s[1]
		if key == quotaKey {
			quota, err := strconv.Atoi(val)
			if err != nil {
				return 0, false, fmt.Errorf("error conversion to int: %w", err)
			}
			// 容器传入 M 单位
			return quota * 1024, true, nil
		}
	}
	return 0, false, nil
}

func getEmptyDirsFromMounts(uid string, mounts []specs.Mount) []string {
	var dirs []string
	path := fmt.Sprintf("kubelet/pods/%s/volumes/kubernetes.io~empty-dir", uid)
	for _, mount := range mounts {
		if strings.Contains(mount.Source, path) {
			dirs = append(dirs, mount.Source)
		}
	}
	return dirs
}

func getUpperDirFromContainer(uid, name string) (string, error) {
	client, err := containerd.New(defaultContainerdSockPath)
	if err != nil {
		return "", fmt.Errorf("connection to containerd failed: %w", err)
	}
	ctx := namespaces.WithNamespace(context.Background(), k8sNamespace)
	containerList, err := client.Containers(ctx, filterLabel(KubernetesPodUIDLabel, uid))
	if err != nil {
		return "", fmt.Errorf("failed to list containers: %w", err)
	}
	if len(containerList) == 0 {
		return "", fmt.Errorf("not found the container, uid: %s, name: %s", uid, name)
	}

	var container containers.Container
	for _, c := range containerList {
		labels, err := c.Labels(ctx)
		if err != nil {
			return "", fmt.Errorf("failed to get container labels: %w", err)
		}
		if kind := labels[KubernetesContainerKindLabel]; kind == KubernetesContainerKindSandbox {
			continue
		}
		if containerName, ok := labels[KubernetesContainerNameLabel]; ok {
			if containerName == name {
				container, err = c.Info(ctx)
				if err != nil {
					return "", fmt.Errorf("failed to get the container info %s: %w", container.ID, err)
				}
			}
		} else {
			return "", fmt.Errorf("failed to get container labels: key %s not found", KubernetesContainerNameLabel)
		}
	}

	snapshotter := client.SnapshotService(container.Snapshotter)
	stat, err := snapshotter.Stat(ctx, container.SnapshotKey)
	if err != nil {
		return "", fmt.Errorf("failed to get the snapshotter info %s: %w", container.SnapshotKey, err)
	}
	upperDir, ok := stat.Labels[upperKey]
	if !ok {
		return "", fmt.Errorf("failed to get the snapshotter upperDir %s: %w", container.SnapshotKey, err)
	}
	// must include the worker directory
	upperDir = strings.Trim(upperDir, "fs")
	return upperDir, nil
}

// filterLabel returns a label filter. Use `%q` here because containerd
// filter needs extra quote to work properly.
func filterLabel(k, v string) string {
	return fmt.Sprintf("labels.%q==%q", k, v)
}

func getMountPointFromPath(path string) (string, error) {
	df := fmt.Sprintf("df '%s' | tail -1 | awk '{ print $6 }'", path)
	cmd := exec.Command("bash", "-c", df)
	point, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("run df command: %w", err)
	}
	return string(point), nil
}
