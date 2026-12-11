//go:build !windows

package main

import "errors"

func profileRoot() (string, error) { return "", errors.New("migration requires Windows amd64") }
