//go:build dl
// +build dl

/*
Copyright 2023    Denglin Technology Inc., All rights reserved

THIS SOFTWARE IS DISTRIBUTED "AS IS", WITHOUT EXPRESS OR
IMPLIED WARRANTIES AND CONDITIONS OF ANY KIND
*/
package device_util

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"

	"github.com/pkg/errors"

	"github.com/NVIDIA/orion-container-runtime/pkg/handlers/dl/common"
)

const (
	DEVICES_PROC    = "/proc/devices"
	MIG_MINORS_PROC = "/proc/driver/denglin-caps/mig-minors"
)

var (
	ErrDriverVersionNotExists = fmt.Errorf("driver version not exists")
	ErrMismatchNumberOfCaps   = fmt.Errorf("the number of gpu-gi-ci0 is not matching")
)

type DeviceUtils struct{}

func (d *DeviceUtils) GetDeviceInfoByPath(path string) (*common.DeviceInfo, error) {
	stat := syscall.Stat_t{}

	if err := syscall.Stat(path, &stat); err != nil {
		return nil, errors.WithMessagef(err, "get device info from path fail")
	}

	major := int64(stat.Rdev / 256)
	minor := int64(stat.Rdev % 256)

	return &common.DeviceInfo{
		Major: major,
		Minor: minor,
		Path:  path,
	}, nil
}

func (d *DeviceUtils) GetCapFile(index uint) (string, error) {
	devFormatStr := fmt.Sprintf("/dev/denglin-caps/gpu%d-gi*-ci0", index)

	files, err := filepath.Glob(devFormatStr)
	if err != nil {
		return "", errors.WithMessagef(err, "device parser fail: %v", devFormatStr)
	}

	if len(files) != 1 {
		return "", errors.WithMessagef(ErrMismatchNumberOfCaps, "files: %v, actual number: %v, expect 1", files, len(files))
	}

	devStr := files[0]

	return devStr, nil
}

func (d *DeviceUtils) GetCapsMajor() (int64, error) {
	return getCapsMajor(DEVICES_PROC)
}

func (d *DeviceUtils) GetCapsMinorList() ([]int64, error) {
	return getCapsMinorList(MIG_MINORS_PROC)
}

func GetDeviceInfoUtils() DeviceUtilsInterface {
	return &DeviceUtils{}
}

func getCapsMajor(path string) (int64, error) {
	var major int64

	file, err := os.Open(path)
	if err != nil {
		return 0, errors.WithMessagef(err, "Couldn't open file %s", path)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		//line:=scanner.Bytes()
		if contain := strings.Contains(line, "denglin-caps"); contain {
			lineList := strings.Fields(line)
			if len(lineList) != 2 {
				return 0, errors.WithMessagef(err, "get caps major fail, Got wrong line in %s, invalid line: %s", path, line)
			}

			major, err = strconv.ParseInt(lineList[0], 10, 64)
			if err != nil {
				return 0, errors.WithMessagef(err, "get caps major fail, Got wrong line in %s: invalid major: %s", path, lineList[0])
			}
		}
	}

	if err = scanner.Err(); err != nil {
		return 0, errors.WithMessagef(err, "Couldn't scanner text file %v", path)
	}

	return major, nil
}

func getCapsMinorList(path string) ([]int64, error) {
	var minorList []int64

	file, err := os.Open(path)
	if err != nil {
		return nil, errors.WithMessagef(err, "Couldn't open file %s", path)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		lineList := strings.Fields(line)
		if len(lineList) != 2 {
			return nil, errors.WithMessagef(err, "get caps minor list fail, Got wrong line in %s, invalid line: %s", path, line)
		}

		minor, err := strconv.ParseInt(lineList[1], 10, 64)
		if err != nil {
			return nil, errors.WithMessagef(err, "get caps minor list fail, Got wrong line in %s: invalid minro: %s", path, lineList[1])
		}

		minorList = append(minorList, minor)
	}

	if err = scanner.Err(); err != nil {
		return nil, errors.WithMessagef(err, "Couldn't scanner text file %v", path)
	}

	return minorList, nil
}

func GetDriverVersion(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", errors.WithMessage(err, "get driver version fail")
	}

	defer file.Close()

	buf := bufio.NewReader(file)

	versionReg, err := regexp.Compile(`driver ver:\s*(\d+\.\d+\.\d+)-.*\s*.*\s*.*`)
	if err != nil {
		return "", errors.WithMessagef(err, "compile version regex fail")
	}

	for {
		line, err := buf.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				break
			} else {
				return "", errors.WithMessage(err, "read device info file fail")
			}
		}

		matches := versionReg.FindAllStringSubmatch(line, -1)
		if len(matches) == 0 {
			continue
		}

		if len(matches[0]) <= 1 {
			continue
		}

		return matches[0][1], nil
	}

	return "", ErrDriverVersionNotExists
}
