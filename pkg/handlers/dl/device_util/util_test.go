//go:build dl
// +build dl

/*
Copyright 2023    Denglin Technology Inc., All rights reserved

THIS SOFTWARE IS DISTRIBUTED "AS IS", WITHOUT EXPRESS OR
IMPLIED WARRANTIES AND CONDITIONS OF ANY KIND
*/
package device_util

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestGetCapsMajor(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		res, err := getCapsMajor("devices")
		require.NoError(t, err)
		require.Equal(t, int64(243), res)
	})
	t.Run("not_exists", func(t *testing.T) {
		res, err := getCapsMajor("not_exists")
		require.Error(t, err)
		require.Equal(t, int64(0), res)
	})
}

func TestGetCapsMinor(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		res, err := getCapsMinorList("mig-minors")
		expect := make([]int64, 0)
		for i := 0; i <= 129; i++ {
			expect = append(expect, int64(i))
		}
		require.NoError(t, err)
		require.Equal(t, expect, res)
	})
	t.Run("not_exists", func(t *testing.T) {
		res, err := getCapsMinorList("not_exists")
		require.Error(t, err)
		require.Empty(t, res)
	})
}

func TestGetDriverVersion(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		res, err := GetDriverVersion("./chip_info")
		require.NoError(t, err)
		require.Equal(t, "5.2.0", res)
	})
	t.Run("not_exits", func(t *testing.T) {
		res, err := GetDriverVersion("./not_exits")
		require.Error(t, err)
		require.Empty(t, res)
	})
}
