package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

func searchOrionCudaLibrary(searchPath string, outputFile string) bool {
	cudaRegNameStr := strings.Join(cudaRegName, "\" -o -name \"")

	cmdStr := "find " + searchPath + " \\( -type f -o -type l \\) -name \"" + cudaRegNameStr + "\" > " + outputFile + " 2>/dev/null"

	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = nil
	cmd.Stderr = nil
	_ = cmd.Run()

	return true
}

func ruleOrionCudaHandler(libInfo *libInfo, orionLibs []libInfo) (int, int) {
	major := versionUnkonw
	minor := versionUnkonw
	originFile, err := os.Readlink(libInfo.fullPath)
	if err == nil {
		for _, eachline := range orionLibs {
			if originFile == eachline.fileName {
				major = eachline.major
				minor = eachline.minor
				return major, minor
			}
		}
	}
	return major, minor
}

func executeUpgradeLink(libInformation []libInfo) bool {
	executeDone := true
	for _, eachline := range libInformation {
		if excludeLibsForMagic(&eachline) {
			continue
		}
		if excludeLibForVersion(fmt.Sprintf("%d.%d", eachline.major, eachline.minor), &eachline) {
			continue
		}
		sourceFile := genLinkSourceFile(eachline.libName, eachline.major, eachline.minor)

		if err := orionRename(eachline.fullPath, ""); err != nil {
			fmt.Println("Fail to remove file :", eachline.fullPath)
		} else if err := os.Symlink(sourceFile, eachline.fullPath); err != nil {
			fmt.Printf("Fail to link library. src: %s, dest: %s, err: %v\n", sourceFile, eachline.fullPath, err)
			executeDone = false
		}
	}
	return executeDone
}

func rmOriginLibs(rootPath string, originOrionPaths []string, orionlibs []libInfo) {
	var orionCommonLibName = []string{
		"liborion_client_base.so",
		"liborion_logger.so",
	}
	rootPathLen := len(rootPath)
	for _, orionLib := range orionlibs {
		orionRename(orionLib.fullPath[rootPathLen:], "")
	}
	for _, libName := range orionCommonLibName {
		for _, libPath := range originOrionPaths {
			targetFile := libPath[rootPathLen:] + "/" + libName
			if isFileExist(targetFile) {
				orionRename(targetFile, "")
				continue
			}
		}
	}
	return
}

func upgradePath(originOrionPaths []string, outputFile string) bool {
	versions := []string{}
	searchPath := strings.Join(originOrionPaths, ",")
	searchOrionCudaLibrary(searchPath, outputFile)
	libInformation, orionlibs, _, ok := parseCudaLibrary(outputFile)
	if !ok {
		os.Exit(1)
	}
	if len(orionlibs) == 0 {
		return false
	}
	// In upgrade mode, magicMode should be disabled. Even it is specified through flags
	bakMagicMode := magicMode
	magicMode = false
	validLibInfo := []libInfo{}
	for _, eachline := range libInformation {
		major, minor := ruleOrionCudaHandler(&eachline, orionlibs)
		if major != versionUnkonw {
			eachline.major = major
			eachline.minor = minor
			validLibInfo = append(validLibInfo, eachline)
			versionStr := strconv.Itoa(eachline.major) + "." + strconv.Itoa(eachline.minor)
			updateFinalCudaVersion(versionStr, &eachline)
			lastMajor = eachline.major
			lastMinor = eachline.minor
		}
	}
	if len(validLibInfo) == 0 {
		magicMode = bakMagicMode
		return false
	}
	for k := range finalCudaVersion {
		versions = append(versions, k)
	}

	fmt.Println("Orion 2.8 detected at", searchPath+". Upgrading ...")
	fmt.Println("Detected installed Orion CUDA version in current system :", versions)

	if bakMagicMode {
		fmt.Println("Magic Mode is disabled for upgrading")
	}
	if !*flagSkipBackup {
		fmt.Println("Warning. Backup/Recover is not supported for upgrading. Ignored")
		*flagSkipBackup = true
	}

	ready := prepareOrionClient(versions, *flagExecuteForce, true)
	if ready {
		// *flagRootFSPath may be changed after change root in the prepareRootFSEnv func
		rootPath := *flagRootFSPath
		if len(rootPath) > 0 {
			// We have to chroot so that we can follow a symlink inside the rootfs
			// We do not chroot at the beginning because in some rootfs, we can not
			// execute external command after chroot.
			if !prepareRootFSEnv(rootPath, &validLibInfo) {
				os.Exit(1)
			}
		}

		if !isFlagSet("orion-path") {
			if ensureCommonSymLink() != nil {
				fmt.Println("Fail to setup Orion common libraries.")
				os.Exit(1)
			}
		}

		execute_res := executeUpgradeLink(validLibInfo)
		rmOriginLibs(rootPath, originOrionPaths, orionlibs)
		if execute_res {
			fmt.Println("Upgrade Success. Orion client", orionVersion, "installed")
		} else {
			fmt.Println("Warning. Some CUDA librairies are unable to be setup since the reason reported above.")
		}
		fmt.Println("")
		return true
	} else {
		fmt.Fprintf(os.Stderr, "Error. Fail to prepare for Orion Runtime upgrading. Environment setup is terminated.\n")
		os.Exit(1)
	}
	magicMode = bakMagicMode
	return false
}

func tryUpgradeOrion(orionlibs []libInfo, path string, inputFilePath string) bool {
	absPath, err := filepath.Abs(path + "/usr/lib/orion")
	if err != nil {
		return false
	}
	searchPath := []string{absPath}
	if upgradePath(searchPath, inputFilePath) {
		return true
	}
	if len(orionlibs) == 0 {
		return false
	}
	searchPath = []string{}
	for _, orionlib := range orionlibs {
		searchPath = append(searchPath, orionlib.dirPath)
	}
	return upgradePath(searchPath, inputFilePath)
}
