package orion

import (
	"bufio"
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/opencontainers/runtime-spec/specs-go"
)

// inject envs into spec config
func (r NvidiaContainerRuntime) InjectEnvForDockerinContainer(spec *specs.Spec) error {
	envVars := os.Environ()
	slog.Info(fmt.Sprintf("envVars:%v", envVars))

	orionEnvList := []string{}
	for _, env := range envVars {
		if strings.HasPrefix(env, "ORION") || strings.HasPrefix(env, "SANDBOX_ID") {
			orionEnvList = append(orionEnvList, env)
		}
	}

	spec.Process.Env = append(spec.Process.Env, orionEnvList...)

	return nil
}

// StripCurrentFromFile 读取指定文件，移除其中所有的 "/current" 子串，并原子替换原文件
func StripCurrentFromFile(filePath string) (string, error) {
	id := uuid.New()
	// tmpPath := "/tmp/runc_deploy.sh"
	runc_deploy_path := fmt.Sprintf("/tmp/%s_deploy.sh", id)

	in, err := os.Open(filePath)
	if err != nil {
		return runc_deploy_path, fmt.Errorf("open input file failed: %w", err)
	}
	defer in.Close()

	out, err := os.Create(runc_deploy_path)
	if err != nil {
		return runc_deploy_path, fmt.Errorf("create temp file failed: %w", err)
	}
	defer func() {
		out.Close()
		// if err != nil {
		// 	_ = os.Remove(runc_deploy_path)
		// }
	}()

	scanner := bufio.NewScanner(in)
	writer := bufio.NewWriter(out)

	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, "/current") {
			line = strings.ReplaceAll(line, "/current", "")
		}

		if _, werr := writer.WriteString(line + "\n"); werr != nil {
			return runc_deploy_path, fmt.Errorf("write temp file failed: %w", werr)
		}
	}

	if serr := scanner.Err(); serr != nil {
		return runc_deploy_path, fmt.Errorf("scan input file failed: %w", serr)
	}

	if ferr := writer.Flush(); ferr != nil {
		return runc_deploy_path, fmt.Errorf("flush temp file failed: %w", ferr)
	}

	return runc_deploy_path, nil
}
