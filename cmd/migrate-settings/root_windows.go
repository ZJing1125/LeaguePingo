//go:build windows

package main

import (
	"errors"
	"golang.org/x/sys/windows"
	"runtime"
)

func profileRoot() (string, error) {
	if runtime.GOARCH != "amd64" {
		return "", errors.New("migration requires Windows amd64")
	}
	root, err := windows.KnownFolderPath(windows.FOLDERID_RoamingAppData, 0)
	if err != nil {
		return "", errors.New("cannot resolve current user profile")
	}
	return root, nil
}
