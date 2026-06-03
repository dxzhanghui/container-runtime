package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

	"github.com/NVIDIA/orion-container-runtime/pkg/neuware"
)

var (
	Version   string
	Branch    string
	BuildNo   string
	BuildTime string
)

var (
	defaultIntallerPath = "/opt/orion/orion_runtime/data/orion-client"
	// to be compatible with orion 2.8
	oldInstallerPrefix = "install-client-"
)

var neuwareVersions = []string{
	"2.5.2",
	"2.6.4",
	"2.7.3",
}

var (
	flagNeuwareVersion string
	flagSearchNeuware  bool
	flagRootFSPath     string
	flagInstallerPath  string
	flagVersion        bool
)

func init() {
	flag.StringVar(&flagNeuwareVersion, "neuware-version", "", "Specify the default Neuware version when it can not be automatically inferred. Valid values are "+strings.Join(neuwareVersions, ", "))
	flag.BoolVar(&flagSearchNeuware, "search", false, "Search neuware version")
	flag.StringVar(&flagRootFSPath, "r", "", "The path of a rootfs.")
	flag.StringVar(&flagInstallerPath, "source", defaultIntallerPath, "The folder where all Orion Client Runtime installers are placed.")
	flag.BoolVar(&flagVersion, "version", false, "Show current version")
	flag.Parse()
}

// InStrings 判断指定的字符串是否存在
func InStrings(a []string, x string) bool {
	if !sort.StringsAreSorted(a) {
		sort.Strings(a)
	}

	i := sort.SearchStrings(a, x)
	return i < len(a) && a[i] == x
}

func main() {
	if flagVersion {
		fmt.Println("Orion MLU environment setup tool")
		fmt.Println("Version:" + Version)
		fmt.Println("Branch:" + Branch)
		fmt.Println("BuildNo:" + BuildNo)
		fmt.Println("BuildTime:" + BuildTime)
		os.Exit(0)
	}

	if flagNeuwareVersion != "" && !InStrings(neuwareVersions, flagNeuwareVersion) {
		fmt.Fprintf(os.Stderr, "Invalid value for flag -neuware-version, valid values are "+strings.Join(neuwareVersions, ", ")+"\n")
		os.Exit(1)
	}

	neuwareVersion, err := tryGetNeuwareVersion()
	if flagSearchNeuware {
		fmt.Fprint(os.Stdout, neuwareVersion)
		os.Exit(0)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to search Neuware version, err: %v\n", err)

		// 未找到，并且没指定时，直接终止
		if flagNeuwareVersion == "" {
			os.Exit(2)
		}

		// 否则用指定的版本进行安装
		neuwareVersion = flagNeuwareVersion
	}

	if err := installForNeuware(neuwareVersion); err == nil {
		os.Exit(0)
	}
}

func tryGetNeuwareVersion() (string, error) {
	ver, err := neuware.FindVersion(flagRootFSPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Failed to find neuware version, err:", err)
		return "", err
	}

	return ver.String(), nil
}

func installForNeuware(version string) error {
	fmt.Fprintln(os.Stdout, "Installing orion for neuware:", version)

	installer := filepath.Join(flagInstallerPath, oldInstallerPrefix+version)
	installerArgs := make([]string, 0)
	if len(flagRootFSPath) > 0 {
		installerArgs = append(installerArgs, "-r", flagRootFSPath)
	}

	installerArgs = append(installerArgs, "-q", "-g")
	cmd := exec.Command("sh", "-c", fmt.Sprintf("%s %s", installer, strings.Join(installerArgs, " ")))
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout, "Install orion for neuware:", version, "success")
	return nil
}
