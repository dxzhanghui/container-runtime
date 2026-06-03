package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

type libInfo struct {
	fullPath   string
	dirPath    string
	fileName   string
	libName    string
	major      int
	minor      int
	versionStr string
}

type libVersion struct {
	major      int
	minor      int
	versionStr string
}

const (
	versionUnkonw = -1
	versionIgnore = -2
	versionRemove = 0
)

var magicMode = false
var magicLibs = "libcuda.so,libnvidia-ml.so,libnvcuvid.so,libnvidia-encode.so,libnccl.so"
var driverLibs = "libcuda.so,libnvidia-ml.so,libnvcuvid.so,libnvidia-encode.so"

const (
	oldDefaultRuntimePath = "/usr/lib/orion"
	ldpreloadFile         = "/etc/ld.so.preload"
	runtimeFolderPrix     = "orion-cuda-"
)

var excludeAbsSearchPath = []string{
	"/etc",
	"/var",
	"/proc",
	"/sys",
	"/bin",
	"/sbin",
	"/boot",
	"/dev",
	"/usr/bin",
	"/usr/include",
	"/usr/src",
}

var excludeRegSearchPath = []string{
	"*/doc/man/*",
	"*/stubs/*",
	"*/usr/lib/orion/*",
	"*/usr/share/orion/*",
	"*/opt/orion/*",
	"*/.orion/*",
}

var cudaRegName = []string{
	"libcu*.so*",
	"libnv*.so*",
	"libnccl*.so*",
	"liborion.cuda-*.so",
}

var systemLibPath = []string{
	"/usr/lib/",
	"/usr/lib64/",
	"/lib/",
	"/lib64/",
}

var systemCUDALib = []string{
	"libcuda.so",
	"libnvidia-ml.so",
	"libnvcuvid.so",
	"libnvidia-encode.so",
}

var cudaCommon = []string{
	"libcudart",
	"libcuda.so",
	"libcublas.so",
	"libcufft.so",
	"libcurand.so",
	"libcusolver.so",
	"libcusparse.so",
	"libcudnn.so",
	// for pytorch libs. e.g. libnvrtc-builtins.so.x.x
	"libnvrtc",
	"libnvToolsExt",
	"libnccl.so",
	"libnvidia-ml.so",
	"libnvcuvid.so",
	"libnvidia-encode.so",
	"libnvjpeg.so",
	"libcupti.so",
	"libcutensor.so",
	"libnvinfer.so",

	"libcufftw.so",
	"libcufile.so",
	"libcusolverMg.so",
	"libcutensorMg.so",
}

var cudaModules = []string{
	"driver",
	"cudart",
	"cudnn",
	"cutensor",
	"nccl",
	"nvinfer",
}

var cuda_9_0 = []string{
	"libnvgraph.so",
}

var cuda_9_1 = []string{
	"libnvgraph.so",
}

var cuda_9_2 = []string{
	"libnvgraph.so",
}

var cuda_10_0 = []string{
	"libnvgraph.so",
}

var cuda_10_1 = []string{
	"libcublasLt.so",
	"libnvgraph.so",
}

var cuda_10_2 = []string{
	"libcublasLt.so",
	"libnvgraph.so",
}

var cuda_11_0 = []string{
	"libcublasLt.so",
}

var cuda_11_1 = []string{
	"libcublasLt.so",
}

var cuda_11_2 = []string{
	"libcublasLt.so",
}

var cuda_11_3 = []string{
	"libcublasLt.so",
}

var cuda_11_4 = []string{
	"libcublasLt.so",
}

var ncclVersions = []string{
	"2.4.8",
	"default",
}

var cudnnVersions = []string{
	"7",
	"8",
	"default",
}

var orionModules = []string{
	"cudart",
	"cudnn",
	"cutensor",
	"nccl",
}

func isLibrarySupport(fileName string) string {
	var libName string
	for _, v := range cudaCommon {
		if strings.HasPrefix(fileName, v) {
			libName = v
			break
		}
	}

	if len(libName) < 1 {
		for _, v := range cuda_10_1 {
			if strings.HasPrefix(fileName, v) {
				libName = v
				break
			}
		}
	}

	if len(libName) > 1 && !strings.HasSuffix(libName, ".so") {
		libName = libName + ".so"
	}

	return libName
}

func updateCudartFolderVersion(major *int, minor *int, libInfo *libInfo) {
	if value, ok := libcudartFolderVersion[libInfo.dirPath]; ok {
		if value.major != versionUnkonw {
			version := libVersion{
				major: versionUnkonw,
				minor: versionUnkonw,
			}

			libcudartFolderVersion[libInfo.dirPath] = version
		}
	} else {
		version := libVersion{
			major: *major,
			minor: *minor,
		}

		libcudartFolderVersion[libInfo.dirPath] = version
	}
}

func backupLDFile() bool {
	ldFile := ldpreloadFile
	if len(*flagRootFSPath) > 0 {
		ldFile = *flagRootFSPath + ldpreloadFile
	}

	if isFileRegular(ldFile) {
		err := os.Rename(ldFile, "/tmp/.orionbak_ldfile")
		if err == nil {
			return true
		}
	}

	return false
}

func recoverLDFile() {
	ldFile := ldpreloadFile
	if len(*flagRootFSPath) > 0 {
		ldFile = *flagRootFSPath + ldpreloadFile
	}

	err := os.Rename("/tmp/.orionbak_ldfile", ldFile)
	if err != nil {
		fmt.Println("Fail to recover LD file. ", err)
	}
}

func tryGetVersionStr(info *libInfo) string {
	isBak := backupLDFile()
	exePath := executeDir + "/orion-get-cuda-version"
	out, err := exec.Command(exePath, "-f", info.fullPath).Output()
	if isBak {
		recoverLDFile()
	}

	if err == nil {
		outStr := strings.Split(strings.TrimSpace(string(out)), ":")
		if len(outStr) == 2 {
			return outStr[1]
		}
	}
	list0 := strings.Split(info.fileName, ".so.")
	if len(list0) == 2 {
		return list0[1]
	}
	return ""
}

func libcudartHandler(libInfo *libInfo) libVersion {
	major := libInfo.major
	minor := libInfo.minor
	defer updateCudartFolderVersion(&major, &minor, libInfo)

	if major != versionUnkonw {
		return libVersion{major, minor, ""}
	}

	isBak := backupLDFile()
	exePath := executeDir + "/orion-get-cuda-version"
	out, err := exec.Command(exePath, "-f", libInfo.fullPath).Output()
	if isBak {
		recoverLDFile()
	}

	if err == nil {
		segs := strings.Split(strings.TrimSpace(string(out)), ":")
		if len(segs) == 2 {
			segs = strings.Split(segs[1], ".")
			if len(segs) == 2 {
				major, minor = tryGetVersionFromName(segs[0], segs[1])
				if major != versionUnkonw {
					return libVersion{major, minor, ""}
				}
			}
		}
	}

	list0 := strings.Split(libInfo.fileName, ".so.")
	if len(list0) != 2 {
		return libVersion{versionUnkonw, versionUnkonw, ""}
	}

	list1 := strings.Split(list0[1], ".")
	if len(list1) < 2 {
		return libVersion{versionUnkonw, versionUnkonw, ""}
	}

	major, minor = tryGetVersionFromName(list1[0], list1[1])
	return libVersion{major, minor, ""}
}

func libcudaHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcublasHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcublasLtHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcufftHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcurandHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcusolverHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcusparseHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcudnnHandler(info *libInfo) libVersion {
	// Only process cudnn lib
	version := libVersion{versionUnkonw, versionUnkonw, ""}
	if info.libName != "libcudnn.so" {
		return version
	}
	if info.major != versionUnkonw {
		version.major = info.major
		version.minor = info.minor
	}
	if info.versionStr != "" {
		version.versionStr = info.versionStr
		return version
	}
	cudnn_version := tryGetVersionStr(info)

	if cudnn_version == "" {
		return version
	}
	list0 := strings.Split(cudnn_version, ".")

	for _, validVersion := range cudnnVersions {
		if validVersion == list0[0] {
			version.versionStr = validVersion
			return version
		}
	}
	return version
}

func libnvrtcHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	list0 := strings.Split(libInfo.fileName, ".so.")
	if len(list0) != 2 {
		return libVersion{versionUnkonw, versionUnkonw, ""}
	}

	list1 := strings.Split(list0[1], ".")
	if len(list1) < 2 {
		return libVersion{versionUnkonw, versionUnkonw, ""}
	}

	major, minor := tryGetVersionFromName(list1[0], list1[1])
	return libVersion{major, minor, ""}
}

func libnvToolsExtHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libnvinferHandler(libInfo *libInfo) libVersion {
	version := libVersion{versionUnkonw, versionUnkonw, ""}
	if libInfo.libName != "libnvinfer.so" {
		return version
	}
	if libInfo.major != versionUnkonw {
		version.major = libInfo.major
		version.minor = libInfo.minor
	}
	if libInfo.versionStr != "" {
		version.versionStr = libInfo.versionStr
		return version
	}
	nvinfer_version := tryGetVersionStr(libInfo)
	if nvinfer_version == "" {
		// For unrecognized version, use magic by default
		if !strings.Contains(unSupOrionLibs[orionVersion], "libnvinfer.so") {
			if !driverOnlyFlagSet {
				magicMode = true
			}
		}
		return version
	}
	list0 := strings.Split(nvinfer_version, ".")

	intVar, err := strconv.Atoi(list0[0])
	// nvinfer <= 7 can be supported only through magic
	// for unrecognized version, use magic by default

	if (err != nil || intVar == 7) && !strings.Contains(unSupOrionLibs[orionVersion], "libnvinfer.so") {
		version.versionStr = "7"
		if !driverOnlyFlagSet {
			magicMode = true
		}
	} else {
		// otherwise, use version 6 to represent the older nvinfer libs, do not replace libnvinfer with version 6
		if intVar <= 6 {
			version.versionStr = "6"
		} else {
			version.versionStr = list0[0]
		}
	}

	return version
}

func libdriverHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}
	if orionVersion < 320 {
		return libVersion{versionUnkonw, versionUnkonw, ""}
	}
	// use the minimum version as driver version for orion 320+
	return libVersion{9, 0, "default"}
}

func libncclHandler(info *libInfo) libVersion {
	// Only process nccl lib
	version := libVersion{versionUnkonw, versionUnkonw, ""}
	if info.libName != "libnccl.so" {
		return version
	}
	if info.major != versionUnkonw {
		version.major = info.major
		version.minor = info.minor
	}
	if info.versionStr != "" {
		version.versionStr = info.versionStr
		return version
	}
	nccl_version := tryGetVersionStr(info)
	if nccl_version == "" {
		return version
	}
	for _, validVersion := range ncclVersions {
		if strings.Contains(validVersion, nccl_version) {
			version.versionStr = validVersion
			return version
		}
	}
	return version
}

func libnvidiaMLHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libnvcuvidHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libnvidiaEncodeHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libnvjpegHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcuptiHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}
	list0 := strings.Split(libInfo.fileName, ".so.")
	if len(list0) != 2 {
		return libVersion{versionUnkonw, versionUnkonw, ""}
	}

	list1 := strings.Split(list0[1], ".")
	if len(list1) < 2 {
		return libVersion{versionUnkonw, versionUnkonw, ""}
	}

	major, minor := tryGetVersionFromName(list1[0], list1[1])
	return libVersion{major, minor, ""}
}

func libnvgraphHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}
func libcutensorHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

func libcufileHandler(libInfo *libInfo) libVersion {
	if libInfo.major != versionUnkonw {
		return libVersion{libInfo.major, libInfo.minor, ""}
	}

	return libVersion{versionUnkonw, versionUnkonw, ""}
}

type libHandler func(*libInfo) libVersion

var libVersionDetector = map[string]libHandler{
	"libcudart.so":        libcudartHandler,
	"libcuda.so":          libdriverHandler,
	"libcublas.so":        libcublasHandler,
	"libcublasLt.so":      libcublasLtHandler,
	"libcufft.so":         libcufftHandler,
	"libcurand.so":        libcurandHandler,
	"libcusolver.so":      libcusolverHandler,
	"libcusparse.so":      libcusparseHandler,
	"libcudnn.so":         libcudnnHandler,
	"libnvrtc.so":         libnvrtcHandler,
	"libnvToolsExt.so":    libnvToolsExtHandler,
	"libnccl.so":          libncclHandler,
	"libnvidia-ml.so":     libdriverHandler,
	"libnvcuvid.so":       libdriverHandler,
	"libnvidia-encode.so": libdriverHandler,
	"libnvjpeg.so":        libnvjpegHandler,
	"libcupti.so":         libcuptiHandler,
	"libnvgraph.so":       libnvgraphHandler,
	"libcutensor.so":      libcutensorHandler,
	"libnvinfer.so":       libnvinferHandler,
	"libcufftw.so":        libcufftHandler,
	"libcufile.so":        libcufileHandler,
	"libcusolverMg.so":    libcusolverHandler,
	"libcutensorMg.so":    libcutensorHandler,
}

var unSupOrionLibs = map[int]string{
	280: "libcutensor.so, libnvinfer.so, libcufftw.so, libcufile.so, libcusolverMg.so, libcutensorMg.so",
	300: "libnvinfer.so, libcutensorMg.so",
}

var libSupportVersion = map[string]int{
	"libcutensor.so":   10010,
	"libnvinfer.so":    10020,
	"libcufile.so":     11040,
	"libcutensorMg.so": 10020,
	"libcublasLt.so":   10010,
	"libcusolverMg":    10010,
}

// libcudartFolderVersion : A map to mark which folder has a libcudaRT library
// If it has the folder path as the key, at least one libcurdart.so is found in the folder
// If it has the folder path as the key and the libversion is {versionUnkonw, versionUnkonw}. at least two libcurdart.so is found in the foler
// When there is only single libcudart.so in the folder, we can use its version to infer other libraries' version
var libcudartFolderVersion = map[string]libVersion{}

// cudaFolderVersion : A map to mark which folder is marked with CUDA version by its folder name
var cudaFolderVersion = map[string]libVersion{}

type ModuleInfo struct {
	modName     string
	versionStr  string
	cudaVersion string
}

var finalCudaVersion = map[string][]ModuleInfo{}
var paddingCudaVersion = map[string][]ModuleInfo{}

var lastMajor = versionUnkonw
var lastMinor = versionUnkonw

var targetMajor = -1
var targetMinor = -1

func searchCudaLibrary(path string, outputFile string) bool {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}

	// var files []string
	// err = filepath.WalkDir(absPath, func(path string, d fs.DirEntry, err error) error {
	// 	if err != nil {
	// 		return nil
	// 	}

	// 	if strings.HasPrefix(path, "/proc") || strings.HasPrefix(path, "/etc") || strings.HasPrefix(path, "/run") {
	// 		return filepath.SkipDir
	// 	}

	// 	if strings.HasPrefix(path, "/bin") || strings.HasPrefix(path, "/usr/bin") || strings.HasPrefix(path, "/dev") {
	// 		return filepath.SkipDir
	// 	}

	// 	if d.Type().IsRegular() {
	// 		files = append(files, path)
	// 	}

	// 	return nil
	// })

	// for _, result := range files {
	// 	fmt.Println(result)
	// }

	pruneAbsPath := strings.Join(excludeAbsSearchPath, "\" -o -path \""+*flagRootFSPath)
	pruneSegPath := strings.Join(excludeRegSearchPath, "\" -o -path \"")
	cudaRegNameStr := strings.Join(cudaRegName, "\" -print -o -type f -name \"")
	cmdStr := "find " + absPath + " \\( -path \"" + *flagRootFSPath + pruneAbsPath + "\" -o -path \"" + pruneSegPath + "\" \\) -prune -o -type f -name \"" + cudaRegNameStr + "\" -print > " + outputFile + " 2>/dev/null"

	if targetMajor <= 0 {
		fmt.Println("Scanning the system for existing CUDA environment ...")
	}

	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = nil
	cmd.Stderr = nil
	err = cmd.Run()

	return true
}

func searchSystemCudaLibrary(path string, outputFile string) bool {
	searchPath := strings.Join(systemLibPath, " ")
	cudaRegNameStr := strings.Join(cudaRegName, "\" -o -name \"")

	cmdStr := "find " + searchPath + " \\( -type f -o -type l \\) -name \"" + cudaRegNameStr + "\" > " + outputFile + " 2>/dev/null"

	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = nil
	cmd.Stderr = nil
	_ = cmd.Run()

	return true
}

func excludeLibsForMagic(info *libInfo) bool {
	if magicMode && !strings.Contains(magicLibs, info.libName) {
		return true
	}
	// nvinfer 7 can be supported only through magic
	if info.libName == "libnvinfer.so" && (info.versionStr == "7" || info.versionStr == "6") {
		return true
	}

	return false
}

func genLinkSourceFile(name string, major int, minor int) string {
	sourceFile := defaultRuntimePath + "/" + runtimeFolderPrix + strconv.Itoa(major) + "." + strconv.Itoa(minor) + "/" + name
	if orionVersion >= 320 && strings.Contains(driverLibs, strings.TrimSuffix(name, ".1")) {
		sourceFile = defaultRuntimePath + "/" + name
	}
	return sourceFile
}

func executeTargetSoftLink(outputFile string) {
	searchSystemCudaLibrary("", outputFile)

	libInformation, _, _, ok := parseCudaLibrary(outputFile)
	if !ok {
		os.Exit(1)
	}

	*flagSkipBackup = true

	for _, eachline := range libInformation {
		if excludeLibsForMagic(&eachline) {
			continue
		}
		if excludeLibForVersion(fmt.Sprintf("%d.%d", targetMajor, targetMinor), &eachline) {
			continue
		}
		sourceFile := genLinkSourceFile(eachline.libName, targetMajor, targetMinor)

		if err := orionRename(eachline.fullPath, ""); err != nil {
			fmt.Println("Fail to remove file :", eachline.fullPath)
		} else if err := os.Symlink(sourceFile, eachline.fullPath); err != nil {
			fmt.Printf("Fail to link library. src: %s, dest: %s, err: %v\n", sourceFile, eachline.fullPath, err)
		}
	}
}

func isOrionLib(fileName string) (int, int) {
	// here we use exact matching
	if !strings.HasPrefix(fileName, "liborion.cuda-") {
		return versionUnkonw, versionUnkonw
	}
	lists := strings.Split(fileName, "cuda-")
	if len(lists) != 2 {
		return versionUnkonw, versionUnkonw
	}
	versions := strings.Split(lists[1], ".")
	if len(versions) != 3 {
		return versionUnkonw, versionUnkonw
	}
	return tryGetVersionFromName(versions[0], versions[1])
}

func parseCudaLibrary(inputFile string) ([]libInfo, []libInfo, int, bool) {
	var libInformation []libInfo
	var orionlibInfo []libInfo
	maxFullPathLength := 0

	// The file is the result of :
	// find / \( -path "/etc" -o -path "/var" -o -path "/proc" -o -path "/sys" -o -path "/bin" -o -path "/sbin" -o -path "/boot" -o -path "/dev" -o -path "/usr/bin" -o -path "/usr/include" -o -path "/usr/src" -o -path "*/doc/man/*" -o -path "*/stubs/*" -o -path "*/usr/lib/orion/*" -o -path "*/usr/share/orion/*" -o -path "*/opt/orion/*" \) -prune -o -type f -name "libcu*.so*" -print -o -type f -name "libnv*.so*" -print -o -type f -name "libnccl*.so*" -print
	file, err := os.Open(inputFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fail to open file %s", inputFile)
		return libInformation, orionlibInfo, maxFullPathLength, false
	}

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	for scanner.Scan() {
		fullPath := scanner.Text()
		dirPath, fileName := filepath.Split(fullPath)
		if len(fileName) < 3 {
			continue
		}

		major, minor := isOrionLib(fileName)
		if major != versionUnkonw {
			orionlibInfo = append(orionlibInfo, libInfo{fullPath, dirPath, fileName, "liborion.so", major, minor, "2.8"})
			continue
		}

		libName := isLibrarySupport(fileName)
		if len(libName) < 1 {
			continue
		}

		libInfo := libInfo{
			fullPath: fullPath,
			dirPath:  dirPath,
			fileName: fileName,
			libName:  libName,
			major:    versionUnkonw,
			minor:    versionUnkonw,
		}

		libInformation = append(libInformation, libInfo)

		fullPathLen := len(fullPath) + 9
		if fullPathLen > maxFullPathLength {
			maxFullPathLength = fullPathLen
		}
	}

	file.Close()
	// increase maxFullPathLength, at least longer than the padding libs, /usr/lib/x86_64-linux-gnu/libnvidia-ml.so.1 and *flagRootFSPath
	minLength := 50
	if len(*flagRootFSPath) > 0 {
		minLength = minLength + len(*flagRootFSPath)
	}

	if maxFullPathLength < minLength {
		maxFullPathLength = minLength
	}
	return libInformation, orionlibInfo, maxFullPathLength, true
}

func tryGetVersionFromName(majorStr string, minorStr string) (int, int) {
	major := versionUnkonw
	minor := versionUnkonw

	if intVar, err := strconv.Atoi(majorStr); err == nil {
		if intVar >= 9 && intVar <= 15 {
			major = intVar
		} else {
			return versionUnkonw, versionUnkonw
		}
	} else {
		return versionUnkonw, versionUnkonw
	}

	if intVar, err := strconv.Atoi(minorStr); err == nil {
		if intVar >= 0 && intVar <= 9 {
			minor = intVar
		} else {
			return versionUnkonw, versionUnkonw
		}
	} else {
		return versionUnkonw, versionUnkonw
	}

	return major, minor
}

func isAllLetter(s string) bool {
	for _, r := range s {
		if (r < 'a' || r > 'z') && (r < 'A' || r > 'Z') {
			return false
		}
	}
	return true
}

func ruleFolderName(libInformation []libInfo) {
	for index, eachline := range libInformation {
		if eachline.major != versionUnkonw {
			continue
		}

		if value, ok := cudaFolderVersion[eachline.dirPath]; ok {
			libInformation[index].major = value.major
			libInformation[index].minor = value.minor
			continue
		}

		lowCase := strings.ToLower(eachline.dirPath)
		lastIndex := strings.LastIndex(lowCase, "/cuda")
		if lastIndex >= 0 {
			cudaFolder := lowCase[lastIndex+1:]
			folderName := strings.SplitN(cudaFolder, "/", 2)[0]
			folderName = strings.Replace(folderName, "-", ".", -1)
			folderName = strings.Replace(folderName, "_", ".", -1)
			folderName = strings.Replace(folderName, " ", ".", -1)

			subFolderName := folderName[4:] // deal with name like "cuda10.3"
			segs := strings.Split(subFolderName, ".")
			segLen := len(segs)
			if segLen < 2 {
				continue
			}

			major, minor := tryGetVersionFromName(segs[0], segs[1])
			if major == versionUnkonw {
				// deal with name like "cuda-10.3", "cudatoolkit-10.3"
				for offset, seg := range segs {
					if len(seg) < 1 {
						continue
					}

					if (offset + 2) > segLen {
						break
					}

					if (seg[0] >= '1') && (seg[0] <= '9') {
						major, minor = tryGetVersionFromName(segs[offset], segs[offset+1])
						if major == versionUnkonw {
							break
						}
					}

					if !isAllLetter(seg) {
						break
					}
				}
			}

			libInformation[index].major = major
			libInformation[index].minor = minor

			if major != versionUnkonw {
				version := libVersion{
					major: major,
					minor: minor,
				}

				cudaFolderVersion[eachline.dirPath] = version
			}
		}
	}
}

func ruleCudaDetector(libInformation []libInfo) {
	for index, eachline := range libInformation {
		version := libVersionDetector[eachline.libName](&eachline)
		libInformation[index].versionStr = version.versionStr
		if version.major != versionUnkonw {
			libInformation[index].major = version.major
			libInformation[index].minor = version.minor
		}
	}
}

// If there is only version of libcudart.so in a folder, then the other uncertern libraries in the same folder
// has the same Orion CUDA version
func ruleLibrarySimilarity(libInformation []libInfo) {
	for index, eachline := range libInformation {
		if eachline.major != versionUnkonw {
			continue
		}

		if value, ok := libcudartFolderVersion[eachline.dirPath]; ok {
			libInformation[index].major = value.major
			libInformation[index].minor = value.minor
		}
	}
}

func ruleTargetCudaVersion(libInformation *[]libInfo) {
	if targetMajor <= 0 || targetMinor < 0 {
		return
	}

	k := 0
	for _, eachline := range *libInformation {
		if eachline.major <= 0 || (eachline.major == targetMajor && eachline.minor == targetMinor) {
			(*libInformation)[k] = eachline
			k++
		}
	}
	*libInformation = (*libInformation)[:k]

	var tmpCudaFolderVersion = map[string]libVersion{}
	for key, value := range cudaFolderVersion {
		if value.major == targetMajor && value.minor == targetMinor {
			tmpCudaFolderVersion[key] = value
		}
	}
	cudaFolderVersion = tmpCudaFolderVersion

	var tmpCudartFolderVersion = map[string]libVersion{}
	for key, value := range libcudartFolderVersion {
		if value.major == targetMajor && value.minor == targetMinor {
			tmpCudartFolderVersion[key] = value
		}
	}
	libcudartFolderVersion = tmpCudartFolderVersion
}

// If there is only one version of libcudart.so in the system, then the other uncertern libraries has the same verison
func ruleCudaRTSimilarity(libInformation []libInfo) {
	major := versionUnkonw
	minor := versionUnkonw
	multiVersion := false
	for _, value := range libcudartFolderVersion {
		if value.major == versionUnkonw {
			multiVersion = true
			break
		}

		if major == versionUnkonw {
			major = value.major
			minor = value.minor
		} else if (major != value.major) || (minor != value.minor) {
			multiVersion = true
			break
		}
	}

	if multiVersion {
		return
	}

	// there is no libcudart.so with certern version, it may be in a folder with certern version
	if major == versionUnkonw {
		for _, value := range cudaFolderVersion {
			if major == versionUnkonw {
				major = value.major
				minor = value.minor
			} else if (major != value.major) || (minor != value.minor) {
				multiVersion = true
				break
			}
		}
	}

	if multiVersion || (major == versionUnkonw) {
		return
	}

	for index, eachline := range libInformation {
		if eachline.major != versionUnkonw {
			continue
		}

		libInformation[index].major = major
		libInformation[index].minor = minor
	}
}

func padOneCudaDriver(name string, targetName string, dirPath string, version libVersion, libDetails *[]string) bool {
	executeDone := true
	targetFile := dirPath + name

	if isFileRegular(targetFile) { // It is a symbol link finally to Orion library
		return true
	}

	bakPath := defaultNativeBakPath + targetFile
	firstLength := strings.Index((*libDetails)[1], "|")

	if isFolderExist(targetFile) {
		fmt.Println("Fail to padding", targetFile, ". It is a folder.")
		executeDone = false
	} else if isFileExist(bakPath) {
		return true
	} else {

		sourceFile := genLinkSourceFile(name, version.major, version.minor)
		bakDir, _ := filepath.Split(bakPath)

		if !*flagSkipBackup && os.MkdirAll(bakDir, 0755) != nil {
			fmt.Println("Fail to bakup library :", targetFile)
			executeDone = false
		} else if isFileExist(targetFile) {
			// it must be a dead symlink file
			if err := orionRename(targetFile, bakPath); err != nil {
				fmt.Println("Fail to bakup library :", targetFile)
				executeDone = false
			} else if err := os.Symlink(sourceFile, targetFile); err != nil {
				fmt.Printf("Fail to link library. src: %s, dest: %s, err: %v\n", sourceFile, targetFile, err)
				executeDone = false
			}
		} else {
			if !*flagSkipBackup && os.Symlink(sourceFile, bakPath) != nil {
				fmt.Println("Fail to bakup library :", targetFile)
				executeDone = false
			} else if err := os.Symlink(sourceFile, targetFile); err != nil {
				fmt.Printf("Fail to link library. src: %s, dest: %s, err: %v\n", sourceFile, targetFile, err)
				executeDone = false
			}
		}
	}

	len0 := len(targetFile)
	paddingLen := firstLength - len0
	line := targetFile + genSpaceLine(paddingLen)
	if executeDone {
		line = fmt.Sprintf("%s|    %2d.%-2d     |  Done\n", line, version.major, version.minor)
	} else {
		line = fmt.Sprintf("%s|    %2d.%-2d     |  Fail\n", line, version.major, version.minor)
	}

	(*libDetails) = append((*libDetails), line)

	return executeDone
}

func padCudaDriverByFolder(folderInfo map[string]libVersion, libDetails *[]string) bool {
	executeDone := true

	for dirPath, value := range folderInfo {
		if value.major != versionUnkonw {
			for _, lib := range systemCUDALib {
				if !padOneCudaDriver(lib, "/"+lib, dirPath, value, libDetails) {
					executeDone = false
				}

				if !padOneCudaDriver(lib+".1", "/"+lib, dirPath, value, libDetails) {
					executeDone = false
				}
			}
		}
	}

	return executeDone
}

// Add libcuda.so and libcuda.so.1 to a folder that has certain CUDA version
func padAllCudaDriver(libDetails *[]string) bool {
	executeDone := true

	if !padCudaDriverByFolder(libcudartFolderVersion, libDetails) {
		executeDone = false
	}

	if !padCudaDriverByFolder(cudaFolderVersion, libDetails) {
		executeDone = false
	}

	if len(finalCudaVersion) == 1 {
		version := libVersion{
			major: lastMajor,
			minor: lastMinor,
		}

		if !isFlagSet("orion-path") {
			for _, lib := range systemCUDALib {
				if !padOneCudaDriver(lib, "/"+lib, "/usr/lib/", version, libDetails) {
					executeDone = false
				}

				if !padOneCudaDriver(lib+".1", "/"+lib, "/usr/lib/", version, libDetails) {
					executeDone = false
				}
			}
		}
	}

	return executeDone
}

func ruleDefaultCudaVersion(cudaVersion string, libInformation []libInfo) {
	if len(cudaVersion) < 3 {
		return
	}

	segs := strings.Split(cudaVersion, ".")
	if len(segs) != 2 {
		fmt.Println("Invalid format of parameter \"cuda-version\". It is ingored.")
		return
	}

	major, minor := tryGetVersionFromName(segs[0], segs[1])
	if major == versionUnkonw {
		fmt.Println("Invalid format of parameter \"cuda-version\". It is ingored.")
		return
	}

	for index, eachline := range libInformation {
		if eachline.major == versionUnkonw {
			libInformation[index].major = major
			libInformation[index].minor = minor
		}
	}
}

func validateFlagVal(flagVal string, validVals []string) bool {
	for _, val := range validVals {
		if val == flagVal {
			return true
		}
	}
	return false
}

func ruleDefaultNcclVersion(ncclVersion string, libInformation []libInfo) {
	// use the latest nccl version by default
	defaultNcclVersion := ncclVersions[len(ncclVersions)-1]
	if ncclVersion != "" {
		defaultNcclVersion = ncclVersion
	}
	for index, info := range libInformation {
		if info.libName == "libnccl.so" {
			// For nccl, we use the default nccl version unless the -nccl-version flag is set
			libInformation[index].versionStr = defaultNcclVersion
		}
	}
}

func ruleDefaultCudnnVersion(cudnnVersion string, libInformation []libInfo) {
	// use the latest cudnn version by default
	defaultCudnnVersion := cudnnVersions[len(cudnnVersions)-1]
	if cudnnVersion != "" {
		defaultCudnnVersion = cudnnVersion
	}
	for index, info := range libInformation {
		if info.libName == "libcudnn.so" {
			if info.versionStr == "" {
				libInformation[index].versionStr = defaultCudnnVersion
			}
		}
	}
}
func ruleSystemPathCudaVersion(libInformation []libInfo) {
	var lineIndex []int
	allVersionIsKnown := true

	for index, eachline := range libInformation {
		if eachline.major == versionUnkonw {
			unknowLibIsSystemCUDA := false
			if isInSystemPath(eachline.dirPath) && isSystemCUDALib(eachline.fileName) {
				lineIndex = append(lineIndex, index)
				unknowLibIsSystemCUDA = true
			}

			if !unknowLibIsSystemCUDA {
				allVersionIsKnown = false
			}
		}
	}

	// Except those systemCUDA lib, all other libraries has certain version
	if allVersionIsKnown {
		for _, index := range lineIndex {
			libInformation[index].major = versionRemove
			libInformation[index].minor = versionRemove
		}
	}
}

func isFileRegular(path string) bool {
	info, err := os.Stat(path)
	if err == nil && !info.IsDir() {
		return true
	}

	return false
}

func isFileExist(path string) bool {
	_, err := os.Lstat(path)
	if err == nil {
		return true
	}
	return false
}

func isFileSymLink(path string) bool {
	info, err := os.Lstat(path)
	if err == nil && (info.Mode()&os.ModeSymlink == os.ModeSymlink) {
		return true
	}

	return false
}

func isFolderExist(path string) bool {
	info, err := os.Stat(path)
	if err == nil && info.IsDir() {
		return true
	}

	return false
}

func isInSystemPath(dirPath string) bool {
	if len(*flagRootFSPath) > 0 {
		dirPath = strings.TrimPrefix(dirPath, *flagRootFSPath)
	}

	for _, sysPath := range systemLibPath {
		if strings.HasPrefix(dirPath, sysPath) {
			return true
		}
	}

	return false
}

func isSystemCUDALib(filename string) bool {
	for _, lib := range systemCUDALib {
		if strings.HasPrefix(filename, lib) {
			return true
		}
	}

	return false
}

func addModuleVersion(modInfo *ModuleInfo, cmd string) string {
	if orionVersion == 280 {
		return cmd
	}
	new_cmd := cmd
	if (modInfo.modName == "nccl" || modInfo.modName == "cudnn") && modInfo.versionStr != "" && modInfo.versionStr != "default" {
		// if modInfo.versionStr is empty, install default version
		new_cmd = cmd + " -e " + modInfo.versionStr
	}
	return new_cmd
}

func genInstallerFile(absolutePath bool, modInfo *ModuleInfo) string {
	installFolder := ""
	fileName := ""
	if orionVersion == 280 {
		fileName = oldInstallerPrefix + modInfo.cudaVersion
		if absolutePath {
			installFolder = *flagInstallerPath + "/"
		}
		return installFolder + fileName
	}
	if modInfo.modName == "driver" {
		fileName = "install-orion-cuda-driver"
	} else {
		fileName = installerPrefix + modInfo.modName + "-" + modInfo.cudaVersion
	}
	if absolutePath {
		installFolder = *flagInstallerPath + "/" + modInfo.modName + "/"
	}
	return installFolder + fileName
}

func genInstallCheckFile(modInfo *ModuleInfo, targetPath string) string {
	targetFile := ""
	if orionVersion == 280 {
		targetFile = targetPath + "/libcudart.so"
		return targetFile
	}
	if modInfo.modName == "driver" {
		targetFile = targetPath + "/libcuda.so"
	} else {
		targetFile = targetPath + "/lib" + modInfo.modName + ".so"
	}
	return targetFile
}

func removeOldFiles(isUpgrade bool) {
	removePath := oldDefaultRuntimePath
	ldFile := ldpreloadFile
	if len(*flagRootFSPath) > 0 {
		removePath = *flagRootFSPath + oldDefaultRuntimePath
		ldFile = *flagRootFSPath + ldpreloadFile
	}
	if isFolderExist(removePath) || isFileRegular(removePath) {
		if isFileRegular(ldFile) {
			cmd := "sed -i '/orionrun.so/d' " + ldFile
			_ = exec.Command("sh", "-c", cmd).Run()
		}
		if isUpgrade {
			return
		}

		err := os.RemoveAll(removePath)
		if err != nil {
			fmt.Println("Warning. Fail to remove", oldDefaultRuntimePath)
		}
	}
}

func genInstallPath(mod *ModuleInfo) string {
	if mod.modName == "driver" {
		return defaultRuntimePath
	}
	return defaultRuntimePath + "/" + runtimeFolderPrix + mod.cudaVersion
}

func validateModules(versions []string, force bool) (bool, []ModuleInfo) {
	var newInstallModules []ModuleInfo
	var misInstallModules []ModuleInfo
	for _, requreVersion := range versions {
		if requreVersion == "x.x" {
			if !force {
				fmt.Println("Some CUDA libraries version can not be detected.")
				return false, newInstallModules
			}

			fmt.Println("Some CUDA libraries version can not be detected. They are left untouched.")
			continue
		}

		for _, cur_module := range finalCudaVersion[requreVersion] {
			installerFile := genInstallerFile(true, &cur_module)
			targetPath := genInstallPath(&cur_module)
			if len(*flagRootFSPath) > 0 {
				targetPath = *flagRootFSPath + targetPath
			}
			targetFile := genInstallCheckFile(&cur_module, targetPath)

			if isFileRegular(installerFile) {
				// If installer exists, it will be installed no matter if the orion runtime has been installed before
				newInstallModules = append(newInstallModules, cur_module)
			} else {
				if !isFileRegular(targetFile) {
					// If neither the installer nor the orion runtime exists, this is an error
					misInstallModules = append(misInstallModules, cur_module)
				}

				// If there is no installer while the orion runtime is already installed before. it is ok
			}
			if orionVersion == 280 {
				// for Orion 2.8.x, there is only one module cudart represent for all modules
				break
			}
		}
	}

	if len(misInstallModules) > 0 {
		var installerFiles []string
		for _, mis_module := range misInstallModules {
			installerFile := genInstallerFile(false, &mis_module)
			installerFiles = append(installerFiles, installerFile)
		}
		fmt.Println("Fail to find Orion installers ["+strings.Join(installerFiles, ", ")+"] in", *flagInstallerPath)
		if !force {
			return false, newInstallModules
		}

		fmt.Println("The above unfound CUDA version is left untouched and the respective Orion Runtime are not set up.")
	}
	return true, newInstallModules
}

func installModules(newInstallModules []ModuleInfo, force bool) bool {
	if len(newInstallModules) > 0 {
		if targetMajor <= 0 {
			fmt.Println("Installing necessary Orion Runtime environment ...")
		}
		if magicMode {
			fmt.Println("Orion Magic Mode is used ...")
		}
		for _, modules := range newInstallModules {
			fileName := genInstallerFile(false, &modules)
			installerFile := genInstallerFile(true, &modules)
			targetPath := genInstallPath(&modules)
			var cmd string
			if len(*flagRootFSPath) > 0 {
				cmd = "mkdir -p " + *flagRootFSPath + targetPath + "; " + installerFile + " -r " + *flagRootFSPath + " -d " + targetPath + " -q "
			} else if isFlagSet("orion-path") {
				cmd = "mkdir -p " + targetPath + "; " + installerFile + " -u -d " + targetPath + " -q "
			} else {
				cmd = "mkdir -p " + targetPath + "; " + installerFile + " -d " + targetPath + " -q "
			}

			cmd = addModuleVersion(&modules, cmd)

			if err := exec.Command("sh", "-c", cmd).Run(); err != nil {
				fmt.Println("Fail to install", fileName, "to", targetPath, err)
				if !force {
					return false
				}
			} else {
				nameStr := modules.modName
				if orionVersion == 280 {
					nameStr = "Runtime"
				}

				if modules.versionStr != "" && orionVersion != 280 {
					fmt.Println("Orion "+nameStr+" version: "+modules.versionStr+" for CUDA", modules.cudaVersion, "is installed to", targetPath)
				} else {
					fmt.Println("Orion "+nameStr+" for CUDA", modules.cudaVersion, "is installed to", targetPath)
				}
			}
		}
	}
	return true
}

func prepareOrionClient(versions []string, force bool, isUpgrade bool) bool {
	removeOldFiles(isUpgrade)
	res, newInstallModules := validateModules(versions, force)
	if !res {
		return res
	}
	return installModules(newInstallModules, force)
}

func genLinkPath(info *libInfo) string {
	if orionVersion >= 320 && strings.Contains(driverLibs, info.libName) {
		return fmt.Sprintf("%s/%s", defaultRuntimePath, info.libName)
	}
	return fmt.Sprintf("%s/%s%d.%d/%s", defaultRuntimePath, runtimeFolderPrix, info.major, info.minor, info.libName)
}

func ensureCommonSymLink() error {
	// Link some Orion dependent libraries into system LD path
	var orionCommonLibName = []string{
		"liborion_client_base.so",
		"liborion_logger.so",
	}

	orionRuntimePath := fmt.Sprintf("%s/%s%d.%d", defaultRuntimePath, runtimeFolderPrix, lastMajor, lastMinor)

	if orionVersion >= 300 {
		orionCommonLibName = []string{
			"liborion_base.so",
			"liborion_logger.so",
		}
		// Default install path for orion libs in orion >= 300
		orionRuntimePath = "/usr/lib"
	}

	for _, dir := range systemLibPath {
		if !isFolderExist(dir) {
			continue
		}

		for _, libName := range orionCommonLibName {
			targetFile := path.Join(dir, libName)
			if isFileExist(targetFile) {
				continue
			}

			err := os.Symlink(path.Join(orionRuntimePath, libName), targetFile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "failed to create symbol link from %s to %s,err:%v",
					path.Join(orionRuntimePath, libName), targetFile, err)
				return err
			}
		}
	}

	return nil
}

func executeSoftLink(versions []string, libInformation []libInfo, libDetails []string) bool {
	executeError := false
	executeIgnore := false
	versionNum := len(versions)
	sysPathLibs := make(map[string][]string)

	secondLegnth := len(libDetails[1]) + 1
	libDetails[1] = strings.TrimSuffix(libDetails[1], "\n") + " | Status\n"
	libDetails[2] = strings.TrimSuffix(libDetails[2], "\n") + "-+-------\n"

	for index, eachline := range libInformation {
		if eachline.major == versionUnkonw {
			executeIgnore = true
			length := len(libDetails[index+3])
			libDetails[index+3] = strings.TrimSuffix(libDetails[index+3], "\n") + genSpaceLine(secondLegnth-length) + "| Ignore\n"
			continue
		}
		if excludeLibsForMagic(&eachline) {
			length := secondLegnth - len(libDetails[index+3])
			if !magicMode && eachline.libName == "libnvinfer.so" && eachline.versionStr == "7" {
				fmt.Println("Warning. libnvinfer.so 7 can be supported only through driver only mode")
				libDetails[index+3] = strings.TrimSuffix(libDetails[index+3], "\n") + genSpaceLine(length) + "|  Fail\n"
				executeError = true
			} else {
				executeIgnore = true
				libDetails[index+3] = strings.TrimSuffix(libDetails[index+3], "\n") + genSpaceLine(length) + "|  Ignore\n"
			}
			continue
		}

		linkPath := genLinkPath(&eachline)
		executeDone := true

		if versionNum == 1 {
			if isInSystemPath(eachline.dirPath) && isSystemCUDALib(eachline.fileName) {
				sysPathLibs[eachline.dirPath] = append(sysPathLibs[eachline.dirPath], eachline.libName)
			}
		}

		if eachline.major == versionRemove {
			bakPath := defaultNativeBakPath + "/" + eachline.dirPath
			if !*flagSkipBackup && os.MkdirAll(bakPath, 0755) != nil {
				fmt.Println("Fail to backup library :", eachline.fullPath)
				executeDone = false
			} else if orionRename(eachline.fullPath, bakPath+"/"+eachline.fileName) != nil {
				fmt.Println("Fail to remove/backup library :", eachline.fullPath)
				executeDone = false
			}
		} else if isFileRegular(linkPath) {
			bakPath := defaultNativeBakPath + "/" + eachline.dirPath
			if !*flagSkipBackup && os.MkdirAll(bakPath, 0755) != nil {
				fmt.Println("Fail to backup library :", eachline.fullPath)
				executeDone = false
			} else if orionRename(eachline.fullPath, bakPath+"/"+eachline.fileName) != nil {
				fmt.Println("Fail to remove/backup library :", eachline.fullPath)
				executeDone = false
			} else if os.Symlink(linkPath, eachline.fullPath) != nil {
				fmt.Println("Fail to link library :", eachline.fullPath)
				executeDone = false
			}
		} else {
			cudaVersion := fmt.Sprintf("%d.%d", eachline.major, eachline.minor)
			orionVersionStr := fmt.Sprintf("v%d.%d.%d", orionVersion/100, (orionVersion%100)/10, orionVersion%10)
			if excludeLibForVersion(cudaVersion, &eachline) {
				fmt.Println(eachline.libName, "not supported for Orion Client("+orionVersionStr+")/Cuda(v"+cudaVersion+"). Upgrade Orion if necessary")
			}
			fmt.Println("Fail to find Orion Runtime for libarary :", eachline.fullPath)
			executeDone = false
		}
		if !executeDone {
			executeError = true
			length := secondLegnth - len(libDetails[index+3])
			libDetails[index+3] = strings.TrimSuffix(libDetails[index+3], "\n") + genSpaceLine(length) + "|  Fail\n"
		} else {
			length := secondLegnth - len(libDetails[index+3])
			libDetails[index+3] = strings.TrimSuffix(libDetails[index+3], "\n") + genSpaceLine(length) + "|  Done\n"
		}
	}

	version := libVersion{
		major: versionUnkonw,
		minor: versionUnkonw,
	}
	if len(sysPathLibs) > 0 {
		// There are existing cuda libs in system Path, so we don't need to pad libcuda.so to
		// user's CUDA folder
		version = libVersion{
			major: lastMajor,
			minor: lastMinor,
		}

		for path, files := range sysPathLibs {
			for _, lib := range files {
				if !padOneCudaDriver(lib, "/"+lib, path, version, &libDetails) {
					executeError = true
				}
			}
		}
	}
	// we should pad driver libs by default as for some nvidia rumtime docker images, there may be no libcuda.so/libcuda.so.1 at all if we change the runtime as orion runtime
	// we should pad driver for orion>=3.2.0 (driver is seperated from cuda runtime) / there is only one cuda version / target version is specified.
	if orionVersion >= 320 || len(versions) == 1 || targetMajor > 0 {
		if orionVersion >= 320 {
			// use default driver version 9.0
			version.major = 9
			version.minor = 0
		} else {
			version = libVersion{
				major: lastMajor,
				minor: lastMinor,
			}
		}
		// add default nvidia runtime path
		allSysPath := append(systemLibPath, "/usr/lib/x86_64-linux-gnu/")
		for _, path := range allSysPath {
			if !isFolderExist(path) {
				continue
			}

			files := []string{"libcuda.so", "libnvidia-ml.so"}
			for _, lib := range files {
				if !padOneCudaDriver(lib, "/"+lib, path, version, &libDetails) {
					executeError = true
				}

				if !padOneCudaDriver(lib+".1", "/"+lib, path, version, &libDetails) {
					executeError = true
				}
			}
		}
	}

	if len(sysPathLibs) == 0 && targetMajor <= 0 {
		if !padAllCudaDriver(&libDetails) {
			executeError = true
		}
	}

	if executeIgnore {
		fmt.Println("Warning. Some CUDA librairies are unable to be setup since their CUDA version cannot be detected.")
	}

	if executeError {
		fmt.Println("Warning. Some CUDA librairies are unable to be setup since the reason reported above.")
	}

	if !executeIgnore && !executeError {
		fmt.Println("Orion Runtime environment has been set up without error.")
	}

	os.Remove(lastLogPath)
	fd, err := os.OpenFile(lastLogPath, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	if err != nil {
		fmt.Println("Error. Fail to create log for current execution.")
	} else {
		errHappen := false
		for _, line := range libDetails {
			if _, err := fd.WriteString(line); err != nil {
				errHappen = true
				break
			}
		}

		fd.Close()
		if errHappen {
			_ = os.Remove(lastLogPath)
		} else if targetMajor <= 0 {
			fmt.Println("Execution status has been saved. Using \"-last-log\" parameter can print out the status again.")
		}
	}

	if targetMajor <= 0 {
		for _, line := range libDetails {
			fmt.Printf("%s", line)
		}
	}

	return true
}

func unifiedDir(path string) string {
	return filepath.Dir(path + "/dir_stub")
}
func recoverNativeCUDA(bakPath string) bool {
	var files []string
	err := filepath.Walk(bakPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return nil
		}

		if info.Mode().IsRegular() {
			files = append(files, path)
		} else if info.Mode()&os.ModeSymlink == os.ModeSymlink {
			files = append(files, path)
		}

		return nil
	})

	if err != nil {
		return false
	}

	noError := true
	prefixLen := len(unifiedDir(defaultNativeBakPath))

	for _, file := range files {
		originPath := file[prefixLen:]

		info, err := os.Lstat(originPath)
		if err == nil {
			if info.Mode()&os.ModeSymlink != os.ModeSymlink {
				fmt.Println(originPath, "is not a symlink. It may has been changed manually. Kip the file.")
				noError = false
				continue
			}

			err = os.Remove(originPath)
			if err != nil {
				fmt.Println("Unable to remove symlink", originPath, err)
				noError = false
				continue
			}
		} else {
			if !os.IsNotExist(err) {
				fmt.Println("Fail to recover ", originPath, err)
				noError = false
				continue
			}
		}

		if !isFileSymLink(file) || !isFileRegular(file) {
			err = os.Rename(file, originPath)
			if err != nil {
				fmt.Println("Fail to recover", originPath, err)
				noError = false
			}
		} else {
			err = os.Remove(file)
			if err != nil {
				fmt.Println("Unable to remove symlink", file, err)
				noError = false
			}
		}

		fmt.Println(file)
	}

	return noError
}

func genSpaceLine(number int) string {
	s := []byte(" ")
	return string(bytes.Repeat(s, number))
}

func logLibraryDetail(maxFullPathLength int, libInformation []libInfo) []string {
	var details []string
	details = append(details, "\n")

	if len(*flagRootFSPath) > 0 {
		maxFullPathLength = maxFullPathLength - len(*flagRootFSPath)
	}

	paddingBefore := (maxFullPathLength - 19) / 2
	length := len("Native CUDA Library")
	paddingAfter := maxFullPathLength - paddingBefore - length
	line := fmt.Sprintf("%sNative CUDA Library%s| CUDA version\n", genSpaceLine(paddingBefore), genSpaceLine(paddingAfter))
	details = append(details, line)

	s := []byte("-")
	line = string(bytes.Repeat(s, maxFullPathLength)) + "+" + string(bytes.Repeat(s, 13))
	details = append(details, line+"\n")

	for _, eachline := range libInformation {
		virtFullPath := eachline.fullPath
		if len(*flagRootFSPath) > 0 {
			virtFullPath = strings.TrimPrefix(eachline.fullPath, *flagRootFSPath)
		}

		length := len(virtFullPath)
		line := fmt.Sprintf("%s%s|    %2d.%-2d\n", virtFullPath, genSpaceLine(maxFullPathLength-length), eachline.major, eachline.minor)
		details = append(details, line)
	}

	return details
}

func prepareRootFSEnv(rootPath string, libInformation *[]libInfo) bool {
	if err := syscall.Chroot(rootPath); err != nil {
		fmt.Println("Fail to change rootfs.", err)
		return false
	}

	rootPathLen := len(rootPath)
	for index, line := range *libInformation {
		(*libInformation)[index].fullPath = line.fullPath[rootPathLen:]
		(*libInformation)[index].dirPath = line.dirPath[rootPathLen:]
	}

	var newLibcudartFolderVersion = map[string]libVersion{}
	for key, value := range libcudartFolderVersion {
		newKey := key[rootPathLen:]
		newLibcudartFolderVersion[newKey] = value
	}
	libcudartFolderVersion = newLibcudartFolderVersion

	var newCudaFolderVersion = map[string]libVersion{}
	for key, value := range cudaFolderVersion {
		newKey := key[rootPathLen:]
		newCudaFolderVersion[newKey] = value
	}
	cudaFolderVersion = newCudaFolderVersion

	*flagRootFSPath = ""
	return true
}

func getModInfo(info *libInfo) ModuleInfo {
	for _, validMods := range cudaModules {
		if strings.Contains(info.libName, validMods) {
			return ModuleInfo{validMods, info.versionStr, ""}
		}
	}
	if orionVersion >= 320 && strings.Contains(driverLibs, info.libName) {
		return ModuleInfo{"driver", "default", "9.0"}
	}
	// lib is one of cudart libs by default
	return ModuleInfo{"cudart", "", ""}
}

func excludeLibForVersion(versionStr string, info *libInfo) bool {
	segs := strings.Split(versionStr, ".")
	if len(segs) != 2 {
		return true
	}
	major, minor := tryGetVersionFromName(segs[0], segs[1])

	unSupLibs := unSupOrionLibs[orionVersion]

	if strings.Contains(unSupLibs, info.libName) {
		return true
	}

	if magicMode && !strings.Contains(magicLibs, info.libName) {
		return true
	}
	if magicMode && info.libName == "libnvinfer.so" && info.versionStr == "7" {
		return true
	}

	supportVersion := libSupportVersion[info.libName]
	if major*1000+minor*10 < supportVersion {
		return true
	}
	return false
}

func updateFinalCudaVersion(versionStr string, info *libInfo) {
	modInfo := getModInfo(info)
	if modInfo.modName == "driver" {
		// we use the minumum cuda version as the default driver version for compatible
		versionStr = "9.0"
	}
	modInfo.cudaVersion = versionStr
	exist := false
	finalVersion := finalCudaVersion[versionStr]
	for _, curModules := range finalVersion {
		if curModules.modName == modInfo.modName && curModules.versionStr == modInfo.versionStr {
			exist = true
			break
		}
	}
	if !exist {
		if !excludeLibForVersion(versionStr, info) {
			finalCudaVersion[versionStr] = append(finalCudaVersion[versionStr], modInfo)
		}
	}
}

func checkUnVersionLib(info *libInfo, force bool) bool {
	if info.major == versionUnkonw {
		if orionVersion < 320 {
			return true
		}
		if strings.Contains(driverLibs, info.libName) {
			return false
		}
		// if we have detect cuda libs without version info, use magic mode
		if !driverOnlyFlagSet {
			magicMode = true
		}
		return true
	}

	return false
}

func isOrionModules(libname string) bool {
	if orionVersion == 280 {
		return false
	}
	for _, name := range cudaModules {
		if strings.Contains(libname, name) {
			return true
		}
	}
	if orionVersion >= 320 && strings.Contains(driverLibs, libname) {
		return true
	}
	return false
}
