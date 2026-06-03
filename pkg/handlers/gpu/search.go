package gpu

import (
	"fmt"
	"os"
	"path/filepath"

	"log/slog"
)

func checkFileExists(root, relPath string) (string, bool) {
	fullPath := filepath.Join(root, relPath)
	if _, err := os.Stat(fullPath); err == nil {
		return fullPath, true
	}
	return "", false
}

func searchFiles(searchRoots, targetFiles []string) []string {
	foundFiles := make(map[string]string)

	for _, target := range targetFiles {
		for _, root := range searchRoots {
			if fullPath, ok := checkFileExists(root, target); ok {
				foundFiles[target] = fullPath
				break
			}
		}
	}

	for _, target := range targetFiles {
		if path, ok := foundFiles[target]; ok {
			slog.Info(fmt.Sprintf("Found: %s => %s", target, path))
		} else {
			slog.Info(fmt.Sprintf("Not found: %s", target))
		}
	}

	searchedFiles := make([]string, 0)
	for _, file := range foundFiles {
		searchedFiles = append(searchedFiles, file)
	}

	return searchedFiles
}

func searchFilesWithPattern(searchRoots []string, pattern string) []string {
	foundFiles := make([]string, 0)

	for _, root := range searchRoots {
		root := fmt.Sprintf("%s/%s", root, pattern)
		candidates, err := filepath.Glob(root)
		if err != nil {
			slog.Warn("search in :%s failed with error:%v", err)
			return nil
		}
		foundFiles = append(foundFiles, candidates...)
	}

	return foundFiles
}
