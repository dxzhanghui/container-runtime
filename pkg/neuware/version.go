package neuware

import (
	"errors"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
)

const (
	defaultNeuwareHome = "/usr/local/neuware"
)

type Version struct {
	major int
	minor int
	patch int
}

func (v *Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.major, v.minor, v.patch)
}

var (
	libFileReg     = regexp.MustCompile(`^libcndrv.so.(\d+)\.(\d+)\.(\d+)$`)
	versionFileReg = regexp.MustCompile(`^Neuware Version (\d+)\.(\d+)\.(\d+)$`)
)

func Parse(ver string) *Version {
	var major, minor, patch int
	fmt.Sscanf(ver, "%d.%d.%d", &major, &minor, &patch)
	return &Version{
		major,
		minor,
		patch,
	}
}

func FindVersion(rootPath string) (*Version, error) {
	var neuwareHome string
	if val, exist := os.LookupEnv("NEUWARE_HOME"); exist {
		neuwareHome = val
	} else {
		neuwareHome = defaultNeuwareHome
	}

	if len(rootPath) > 0 {
		oldRoot, err := os.Open("/")
		if err != nil {
			fmt.Fprintln(os.Stderr, "Failed to open old root")
			return nil, err
		}
		defer oldRoot.Close()

		if err := syscall.Chroot(rootPath); err != nil {
			fmt.Fprintln(os.Stderr, "Failed to chroot, rootPath: "+rootPath)

			// 如果 chroot 失败，则尝试直接拼接路径
			neuwareHome = filepath.Join(rootPath, neuwareHome)
		} else {
			defer func() {
				if err := oldRoot.Chdir(); err != nil {
					fmt.Fprintln(os.Stderr, "Failed to chdir old root")
				}
				if err := syscall.Chroot("."); err != nil {
					fmt.Fprintln(os.Stderr, "Failed to chroot back root")
				}
			}()
		}
	}

	neuwareLibVer, err := findFromLibFile(neuwareHome)
	if err == nil {
		return neuwareLibVer, nil
	}

	neuwareLibVer, err = findFromVersionFile(neuwareHome)
	if err == nil {
		return neuwareLibVer, nil
	}

	return nil, errors.New("the neuware lib version can not be found")
}

// findFromLibFile
// 检查 /usr/local/neuware/lib64/ibcndrv.so.1.7.3 这样的文件，取末尾部分为版本号，首位加 1 就是当前版本号
func findFromLibFile(neuwareHome string) (*Version, error) {
	path := filepath.Join(neuwareHome, "lib64")
	info, err := os.Stat(path)
	if err != nil {
		if !os.IsExist(err) {
			fmt.Fprintln(os.Stderr, "The neuware lib path not exist: "+path)
			return nil, err
		}

		fmt.Fprintln(os.Stderr, "Stat the neuware lib path failed: "+path)
		return nil, err
	}

	if !info.IsDir() {
		fmt.Fprintln(os.Stderr, "The neuware lib path is not a directory: "+path)
		return nil, err
	}

	infos, err := ioutil.ReadDir(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Read the neuware lib path failed: "+path)
		return nil, err
	}

	for _, file := range infos {
		filename := file.Name()
		if libFileReg.MatchString(filename) {
			submatch := libFileReg.FindStringSubmatch(filename)
			major, _ := strconv.Atoi(submatch[1])
			minor, _ := strconv.Atoi(submatch[2])
			patch, _ := strconv.Atoi(submatch[3])
			return &Version{
				major + 1,
				minor,
				patch,
			}, nil
		}
	}

	return nil, errors.New("the neuware version not found from lib file")
}

// findFromVersionFile
// 检查 /usr/local/neuware/version.txt 文件内容确定版本号
func findFromVersionFile(neuwareHome string) (*Version, error) {
	path := filepath.Join(neuwareHome, "version.txt")
	info, err := os.Stat(path)
	if err != nil {
		if !os.IsExist(err) {
			fmt.Fprintln(os.Stderr, "The neuware version file does not exist: "+path)
			return nil, err
		}

		fmt.Fprintln(os.Stderr, "Stat the neuware version file failed: "+path)
		return nil, err
	}

	if info.IsDir() {
		fmt.Fprintln(os.Stderr, "The neuware version file path is a directory: "+path)
		return nil, err
	}

	content, err := ioutil.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Read the neuware version file failed: "+path)
		return nil, err
	}

	if versionFileReg.Match(content) {
		submatch := versionFileReg.FindStringSubmatch(string(content))
		major, _ := strconv.Atoi(submatch[1])
		minor, _ := strconv.Atoi(submatch[2])
		patch, _ := strconv.Atoi(submatch[3])
		return &Version{
			major,
			minor,
			patch,
		}, nil
	}

	return nil, errors.New("the neuware lib version not found from version file")
}
