package dcu

import (
	"fmt"
	"log/slog"
	"testing"
)

func TestDevices(t *testing.T) {
	deviceMap := getDevices()
	slog.Info(fmt.Sprintf("get device map:%v", deviceMap))
}
