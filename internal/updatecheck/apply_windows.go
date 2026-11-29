//go:build windows

package updatecheck

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
)

func canSelfUpdate() bool { return true }

func canWriteExecutableDir() (string, bool) {
	exe, err := os.Executable()
	if err != nil {
		return "", false
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil || !strings.HasSuffix(strings.ToLower(exe), ".exe") {
		return "", false
	}
	probe, err := os.CreateTemp(filepath.Dir(exe), ".leaguepingo-write-check-*")
	if err != nil {
		return exe, false
	}
	name := probe.Name()
	_ = probe.Close()
	_ = os.Remove(name)
	return exe, true
}

func applyVerifiedFile(stagedPath, exePath string, isInstaller bool, quit func()) error {
	if isInstaller {
		cmd := exec.Command(stagedPath)
		if err := cmd.Start(); err != nil {
			return err
		}
		if quit != nil {
			quit()
		}
		return nil
	}
	if exePath == "" || !strings.HasSuffix(strings.ToLower(exePath), ".exe") {
		return errors.New("invalid executable path")
	}
	pid := os.Getpid()
	scriptPath := filepath.Join(os.TempDir(), fmt.Sprintf("leaguepingo-update-%d.cmd", pid))
	bakPath := exePath + ".bak"
	script := fmt.Sprintf("@echo off\r\n"+
		"setlocal\r\n"+
		"set \"PID=%d\"\r\n"+
		"set \"EXE=%s\"\r\n"+
		"set \"NEW=%s\"\r\n"+
		"set \"BAK=%s\"\r\n"+
		"for /L %%%%i in (1,1,30) do (\r\n"+
		"  tasklist /FI \"PID eq %%PID%%\" 2>nul | find \"%%PID%%\" >nul\r\n"+
		"  if errorlevel 1 goto replace\r\n"+
		"  ping -n 2 127.0.0.1 >nul\r\n"+
		")\r\n"+
		":replace\r\n"+
		"if exist \"%%BAK%%\" del /F /Q \"%%BAK%%\" >nul 2>&1\r\n"+
		"move /Y \"%%EXE%%\" \"%%BAK%%\" >nul 2>&1\r\n"+
		"move /Y \"%%NEW%%\" \"%%EXE%%\" >nul 2>&1\r\n"+
		"if not exist \"%%EXE%%\" (\r\n"+
		"  if exist \"%%BAK%%\" move /Y \"%%BAK%%\" \"%%EXE%%\" >nul 2>&1\r\n"+
		"  goto cleanup\r\n"+
		")\r\n"+
		"start \"\" \"%%EXE%%\"\r\n"+
		":cleanup\r\n"+
		"del /F /Q \"%%~f0\" >nul 2>&1\r\n", pid, exePath, stagedPath, bakPath)
	if err := os.WriteFile(scriptPath, []byte(script), 0o700); err != nil {
		return err
	}
	cmd := exec.Command("cmd.exe", "/C", scriptPath)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	if err := cmd.Start(); err != nil {
		_ = os.Remove(scriptPath)
		return err
	}
	if quit != nil {
		quit()
	}
	return nil
}
