/*
 * Copyright (c) 2019-2021, Virtaitech (virtaitech.com).  All rights reserved.
 */

package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

var (
	Version   string
	BuildNo   string
	BuildTime string
)

var (
	flagInstallerPath *string
	flagRootFSPath    *string
	flagExecuteForce  *bool
	flagSkipBackup    *bool
)

var (
	executeDir        string
	orionVersion      = -1
	driverOnlyFlagSet = false
)

func isFlagSet(name string) bool {
	ok := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == name {
			ok = true
		}
	})

	return ok
}

const (
	defaultOrionPath    = "/opt/orion"
	defaultIntallerPath = "/opt/orion/orion_runtime/data/orion-client"
	installerPrefix     = "install-orion-"
	// to be compatible with orion 2.8
	oldInstallerPrefix = "install-client-"
)

var defaultRuntimePath = defaultOrionPath + "/lib"
var defaultNativeBakPath = defaultOrionPath + "/native-bak"
var lastLogPath = defaultOrionPath + "/.last_setup.log"

func getOrionVersion() int {
	info, err := os.Stat(*flagInstallerPath)
	if err != nil || !info.IsDir() {
		return versionUnkonw
	}
	cmdStr := "find " + *flagInstallerPath + " -maxdepth 2 -name " + installerPrefix + "* |head -1"
	out, err := exec.Command("sh", "-c", cmdStr).Output()
	if err == nil && string(out) != "" {
		cmdStr = strings.TrimSpace(string(out)) + " -v |head -1"
		out, err = exec.Command("sh", "-c", cmdStr).Output()
		if err == nil {
			infos := strings.Split(string(out), ":")
			if len(infos) < 2 || len(infos[1]) > 10 {
				return versionUnkonw
			}
			numbers := strings.ReplaceAll(strings.TrimPrefix(strings.TrimSpace(infos[1]), "v"), ".", "")
			versionInt, err := strconv.Atoi(numbers)
			if err == nil {
				return versionInt
			} else {
				return versionUnkonw
			}
		}
	}
	cmdStr = "find " + *flagInstallerPath + "  -maxdepth 1 -name " + oldInstallerPrefix + "* |wc -l"
	out, err = exec.Command("sh", "-c", cmdStr).Output()
	if err == nil {
		num := strings.TrimSpace(string(out))
		if num != "0" {
			return 280
		}
	}
	return versionUnkonw
}

func orionRename(oldPath string, newPath string) error {
	if *flagSkipBackup {
		return os.RemoveAll(oldPath)
	}

	return os.Rename(oldPath, newPath)
}

func main() {
	flag.CommandLine = flag.NewFlagSet(os.Args[0], flag.ExitOnError)
	flagLastLog := flag.Bool("last-log", false, "Print out the last execution status.")
	flagCheckNative := flag.Bool("native", false, "Just print out the native CUDA libraries without changing the environment.")
	flagReviewNative := flag.Bool("review", false, "Print out the CUDA version for each native CUDA library.")
	flagExecute := flag.Bool("execute", false, "Execute the action to setup Orion environment. It is ignored when using parameter \"-native\"")
	flagSkipBackup = flag.Bool("skip-backup", true, "Do not backup native CUDA libraires. Native CUDA library can not be recovered.")
	flagExecuteForce = flag.Bool("force", false, "Work with parameter \"-execute\". Execute the action even when some CUDA libraries can not be setup.")
	flagInstallerPath = flag.String("source", defaultIntallerPath, "The folder where all Orion Client Runtime installers are placed.")
	flagInputFilePath := flag.String("input", "", "The file which has a library file list.")
	flagOrionPath := flag.String("orion-path", defaultOrionPath, "The folder to install Orion Client Runtime.")
	flagDefaultVersion := flag.String("cuda-version", "", "Specify the default CUDA version when it can not be automatically inferred. For example, 10.0, 11.4")
	flagNcclDefaultVersion := flag.String("nccl-version", "", "Specify the default NCCL version when it can not be automatically inferred. Valid values are "+strings.Join(ncclVersions, ", "))
	flagCudnnDefaultVersion := flag.String("cudnn-version", "", "Specify the default CUDNN version when it can not be automatically inferred. Valid values are "+strings.Join(cudnnVersions, ", "))
	flagTargetVersion := flag.String("target-version", "", "Set up Orion environment for only the specify one CUDA version. Other CUDA version is untouched. For example, 10.0, 11.4")
	flagSearchPath := flag.String("path", "/", "The basic path to search all native cuda library.")
	flagRootFSPath = flag.String("r", "", "The path of a rootfs.")
	flagRecoverNative := flag.Bool("recover", false, "Recover the Origin CUDA environment from backup folder : "+defaultNativeBakPath)
	flagBinayVersionA := flag.Bool("version", false, "Print binary version information.")
	flagBinayVersionB := flag.Bool("v", false, "Print binary version information.")
	flagExcludeFilePath := flag.String("exclude-path", "", "The paths excluded for searching native cuda libs. Use comma as separator for several paths")
	flagDriverOnly := flag.Bool("driver-only", false, "Install Orion with only cuda driver libs. e.g. -driver-only=true")
	flag.Parse()

	*flagRootFSPath = strings.TrimSuffix(*flagRootFSPath, "/")
	if isFlagSet("r") && !filepath.IsAbs(*flagRootFSPath) {
		fmt.Fprintf(os.Stderr, "Invalid parameter \"-r\". The rootfs path must be absolute.")
		os.Exit(1)
	}

	if isFlagSet("r") && isFlagSet("orion-path") {
		fmt.Fprintf(os.Stderr, "Parameter \"-r\" should not be used with parameter \"orion-path\".")
		os.Exit(1)
	}

	if *flagBinayVersionA || *flagBinayVersionB {
		fmt.Println("Orion Environment Setup Tool")
		fmt.Println("	Version:" + "3.2.0")
		fmt.Println("	BuildDate:" + BuildTime)
		fmt.Println("	BuildNo:" + BuildNo)
		os.Exit(0)
	}

	if isFlagSet("nccl-version") && !validateFlagVal(*flagNcclDefaultVersion, ncclVersions) {
		fmt.Fprintf(os.Stderr, "Invalid value for flag -nccl-version, valid values are "+strings.Join(ncclVersions, ", ")+"\n")
		os.Exit(1)
	}
	if isFlagSet("cudnn-version") && !validateFlagVal(*flagCudnnDefaultVersion, cudnnVersions) {
		fmt.Fprintf(os.Stderr, "Invalid value for flag -cudnn-version, valid values are "+strings.Join(cudnnVersions, ", ")+"\n")
		os.Exit(1)
	}

	if isFlagSet("target-version") {
		segs := strings.Split(*flagTargetVersion, ".")
		if len(segs) != 2 {
			fmt.Fprintf(os.Stderr, "Parameter \"-target-version\" is with invalid format.")
			os.Exit(1)
		}

		var err error
		if targetMajor, err = strconv.Atoi(segs[0]); err != nil {
			fmt.Fprintf(os.Stderr, "Parameter \"-target-version\" is with invalid format.")
			os.Exit(1)
		}

		if targetMinor, err = strconv.Atoi(segs[1]); err != nil {
			fmt.Fprintf(os.Stderr, "Parameter \"-target-version\" is with invalid format.")
			os.Exit(1)
		}

		*flagExecute = true
	}

	binPath, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fail to get executable path.")
		os.Exit(1)
	}
	executeDir = filepath.Dir(binPath)

	if isFlagSet("orion-path") {
		if !filepath.IsAbs(*flagOrionPath) {
			fmt.Fprintf(os.Stderr, "Invalid parameter \"orion-path\". The path must be absolute.")
			os.Exit(1)
		}

		defaultRuntimePath = *flagOrionPath + "/lib"
		defaultNativeBakPath = *flagOrionPath + "/native-bak"
		lastLogPath = *flagOrionPath + "/.last_setup.log"
		excludeAbsSearchPath = append(excludeAbsSearchPath, *flagOrionPath)
	}

	if isFlagSet("exclude-path") {
		excludesPaths := strings.Split(*flagExcludeFilePath, ",")
		for _, eachpath := range excludesPaths {
			if eachpath == "" {
				// for robustness
				continue
			}
			if !filepath.IsAbs(eachpath) {
				fmt.Fprintf(os.Stderr, "Invalid parameter \"exclude-path\". The path "+eachpath+" must be absolute.")
				os.Exit(1)
			}
			excludeAbsSearchPath = append(excludeAbsSearchPath, unifiedDir(eachpath))
		}
	}

	// if isFlagSet("p") {
	//     path, err := filepath.EvalSymlinks(*flagSearchPath)
	//     if err != nil {
	//         fmt.Println("Read file error.", err)
	//     } else {
	//         fmt.Println(path)
	//     }
	//     os.Exit(0)
	// }
	driverOnlyFlagSet = isFlagSet("driver-only")
	if *flagDriverOnly {
		magicMode = true
	}

	if *flagLastLog {
		if len(*flagRootFSPath) > 0 {
			if err := syscall.Chroot(*flagRootFSPath); err != nil {
				fmt.Println("Fail to change rootfs.", err)
				os.Exit(1)
			}
		}

		if !isFileRegular(lastLogPath) {
			fmt.Fprintf(os.Stderr, "No log exists in the system.")
			os.Exit(1)
		}

		data, err := os.ReadFile(lastLogPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Fail to read last log file %s,err: %v", lastLogPath, err)
			os.Exit(1)
		}

		fmt.Printf("%s", data)
		os.Exit(0)
	}

	if *flagRecoverNative {
		if len(*flagRootFSPath) > 0 {
			if err := syscall.Chroot(*flagRootFSPath); err != nil {
				fmt.Println("Fail to change rootfs.", err)
				os.Exit(1)
			}
		}

		if recoverNativeCUDA(defaultNativeBakPath) {
			fmt.Println("All CUDA environment is recovered.")
			os.RemoveAll(defaultNativeBakPath)
			os.Exit(0)
		}

		fmt.Fprintf(os.Stderr, "Not all CUDA environment is recovered. The origin files are still in foler %s\n", defaultNativeBakPath)
		fmt.Fprintf(os.Stderr, "Please manually do recovering by moving the origin files to the respective location.\n")
		os.Exit(1)
	}

	keepInputFile := false
	if isFlagSet("input") {
		keepInputFile = true
	} else {
		if isFlagSet("r") {
			// if -r parameter is used, -path parameter is ignored
			*flagSearchPath = *flagRootFSPath
		}

		*flagInputFilePath = fmt.Sprintf("/tmp/.orion-setup.%s", strconv.Itoa(os.Getpid()))
		if !searchCudaLibrary(*flagSearchPath, *flagInputFilePath) {
			fmt.Fprintf(os.Stderr, "Fail to check native CUDA libraries.\n")
			os.Exit(1)
		}
	}

	libInformation, orionlibs, maxFullPathLength, ok := parseCudaLibrary(*flagInputFilePath)
	if !ok {
		fmt.Fprintln(os.Stderr, "Failed to parse cuda library")
		os.Exit(1)
	}

	if !keepInputFile {
		_ = os.Remove(*flagInputFilePath)
	}

	orionVersion = getOrionVersion()
	if !*flagCheckNative && !*flagReviewNative {
		// In excute mode, check the orion client version and try to upgrade Orion
		if orionVersion == -1 {
			fmt.Println("Fail to Find/Recognize Orion installers in", *flagInstallerPath)
			os.Exit(1)
		}
		if orionVersion != 280 {
			if tryUpgradeOrion(orionlibs, *flagSearchPath, *flagInputFilePath) {
				os.Exit(0)
			}
		}
		if orionVersion < 320 && magicMode {
			orionVersionStr := fmt.Sprintf("v%d.%d.%d", orionVersion/100, (orionVersion%100)/10, orionVersion%10)
			fmt.Println("Warning. driver-only flag is ignored for Orion", orionVersionStr)
			magicMode = false
		}
	}

	if len(libInformation) == 0 && targetMajor <= 0 {
		fmt.Println("No matched library needs to be set up.")
		os.Exit(2)
	}

	if *flagCheckNative && !*flagReviewNative {
		// If check native CUDA without review CUDA version. Only the libraries are output
		for _, eachline := range libInformation {
			fmt.Println(eachline.fullPath)
		}
		os.Exit(0)
	}

	ruleFolderName(libInformation)
	ruleCudaDetector(libInformation)
	ruleLibrarySimilarity(libInformation)
	ruleTargetCudaVersion(&libInformation)
	ruleCudaRTSimilarity(libInformation)
	ruleDefaultCudaVersion(*flagDefaultVersion, libInformation)
	ruleDefaultNcclVersion(*flagNcclDefaultVersion, libInformation)
	ruleDefaultCudnnVersion(*flagCudnnDefaultVersion, libInformation)
	ruleSystemPathCudaVersion(libInformation)
	libraryDetails := logLibraryDetail(maxFullPathLength, libInformation)

	hasUnVersionLib := false
	var removeVersionLibs []libInfo
	for _, eachline := range libInformation {
		if checkUnVersionLib(&eachline, *flagExecuteForce) {
			hasUnVersionLib = true
		} else if eachline.major > 0 {
			versionStr := strconv.Itoa(eachline.major) + "." + strconv.Itoa(eachline.minor)
			updateFinalCudaVersion(versionStr, &eachline)
			lastMajor = eachline.major
			lastMinor = eachline.minor
		} else if eachline.major == versionRemove {
			removeVersionLibs = append(removeVersionLibs, eachline)
		}
	}
	// Install system libs with removeVersion for padding
	for _, eachline := range removeVersionLibs {
		if isOrionModules(eachline.libName) {
			for cuda_version := range finalCudaVersion {
				updateFinalCudaVersion(cuda_version, &eachline)
			}
		}
	}

	var versions []string
	if hasUnVersionLib {
		versions = append(versions, "x.x")
	}

	if orionVersion >= 320 {
		// Try to add driver module by default in case we have detected cuda libs without any driver libs
		info := libInfo{"", "", "libcuda.so", "libcuda.so", 9, 0, "9.0"}
		updateFinalCudaVersion("9.0", &info)
	}

	for k := range finalCudaVersion {
		versions = append(versions, k)
	}

	if *flagReviewNative && len(libInformation) > 0 {
		for _, line := range libraryDetails {
			fmt.Printf("%s", line)
		}

		if hasUnVersionLib {
			fmt.Println("")
			fmt.Println("Some CUDA libraries version can not be automatically inferred.")
			fmt.Println("Using parameter \"--target-version\" will install one version and ignore other versions.")
			fmt.Println("Using parameter \"--cuda-version\" will assign a version for these unknown libraries.")
		}
	}

	if *flagCheckNative {
		// If check native CUDA and review CUDA version, end to do any action.
		os.Exit(0)
	}

	if targetMajor <= 0 {
		fmt.Println("Detected native CUDA version in current system :", versions)
	}

	if *flagExecute {
		if targetMajor > 0 {
			targetVersionStr := strconv.Itoa(targetMajor) + "." + strconv.Itoa(targetMinor)
			if _, ok := finalCudaVersion[targetVersionStr]; !ok {
				versions = append(versions, targetVersionStr)
			}
		}
		ready := prepareOrionClient(versions, *flagExecuteForce, false)
		if ready {
			if len(*flagRootFSPath) > 0 {
				// We have to chroot so that we can follow a symlink inside the rootfs
				// We do not chroot at the beginning because in some rootfs, we can not
				// execute external command after chroot.
				if !prepareRootFSEnv(*flagRootFSPath, &libInformation) {
					os.Exit(1)
				}
			}

			if !isFlagSet("orion-path") {
				if ensureCommonSymLink() != nil {
					fmt.Println("Fail to setup Orion common libraries.")
					os.Exit(1)
				}
			}

			executeSoftLink(versions, libInformation, libraryDetails)
		} else {
			fmt.Fprintf(os.Stderr, "Error. Fail to prepare for Orion Runtime. Environment setup is terminated.\n")
			os.Exit(1)
		}

		if targetMajor > 0 {
			executeTargetSoftLink(*flagInputFilePath)
		}
	}
}
