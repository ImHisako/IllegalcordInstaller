/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2023 Vendicated and Vencord contributors
 */

package installer

import (
	"equilotl/buildinfo"
	"equilotl/log"
	"errors"
	"fmt"
	"os"
	path "path/filepath"
	"runtime"
	"time"
)

var IsSelfOutdated = false
var SelfUpdateCheckDoneChan = make(chan bool, 1)

func init() {
	//goland:noinspection GoBoolExpressions
	if buildinfo.InstallerTag == buildinfo.VersionUnknown {
		log.Updates.Debug("Disabling self updater as this is not a release build")
		return
	}

	go deleteOldExecutable()

	go func() {
		log.Updates.Debug("Checking for installer updates...")

		res, err := getGithubRelease(installerReleaseUrl)
		if err != nil {
			log.Updates.Warn("Failed to check for self updates:", err)
			SelfUpdateCheckDoneChan <- false
		} else {
			IsSelfOutdated = res.TagName != buildinfo.InstallerTag
			log.Updates.Debug("Installer update available:", IsSelfOutdated)
			SelfUpdateCheckDoneChan <- true
		}
	}()
}

func GetInstallerDownloadLink() string {
	return installerDownloadLink(runtime.GOOS, runtime.GOARCH, buildinfo.UiType == buildinfo.UiTypeCli)
}

func installerDownloadLink(goos, goarch string, cli bool) string {
	const BaseUrl = InstallerRepo + "/releases/latest/download/"
	if goarch != "amd64" && goarch != "arm64" {
		return ""
	}
	switch goos {
	case "windows":
		filename := ternary(cli, "IllegalotlCli", "Illegalotl")
		if goarch == "arm64" {
			filename += "-arm64"
		}
		return BaseUrl + filename + ".exe"
	case "darwin":
		if cli {
			return BaseUrl + "IllegalotlCli-" + ternary(goarch == "amd64", "x64", "arm64")
		}
		switch goarch {
		case "amd64":
			return BaseUrl + "Illegalotl-x64.dmg"
		case "arm64":
			return BaseUrl + "Illegalotl-arm64.dmg"
		default:
			return ""
		}
	case "linux":
		filename := ternary(cli, "IllegalotlCli-linux", "Illegalotl")
		if goarch == "arm64" {
			filename += "-arm64"
		}
		return BaseUrl + filename
	default:
		return ""
	}
}

func CanUpdateSelf() bool {
	//goland:noinspection GoBoolExpressions
	return IsSelfOutdated && runtime.GOOS != "darwin"
}

func UpdateSelf(download *Download) error {
	if !CanUpdateSelf() {
		return errors.New("Cannot update self. Either no update available or macos")
	}

	url := GetInstallerDownloadLink()
	if url == "" {
		return errors.New("Failed to get installer download link")
	}

	log.Updates.Debug("Updating self from", url)

	ownExePath, err := os.Executable()
	if err != nil {
		return err
	}

	ownExeDir := path.Dir(ownExePath)

	tmp, err := os.CreateTemp(ownExeDir, "IllegalotlUpdate")
	if err != nil {
		return fmt.Errorf("Failed to create tempfile: %w", err)
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()
	if err = tmp.Chmod(0o755); err != nil {
		return fmt.Errorf("Failed to chmod 755 %s: %w", tmp.Name(), err)
	}

	if err := download.fetch(url, tmp, 0); err != nil {
		return err
	}

	if err = tmp.Close(); err != nil {
		return err
	}

	if err := download.beginApply(); err != nil {
		return err
	}
	if err = os.Remove(ownExePath); err != nil {
		if err = os.Rename(ownExePath, ownExePath+".old"); err != nil {
			return fmt.Errorf("Failed to remove/rename own executable: %w", err)
		}
	}

	if err = os.Rename(tmp.Name(), ownExePath); err != nil {
		return fmt.Errorf("Failed to replace self with updated executable. Please manually redownload the installer: %w", err)
	}

	return nil
}

func deleteOldExecutable() {
	ownExePath, err := os.Executable()
	if err != nil {
		return
	}

	for range 10 {
		err = os.Remove(ownExePath + ".old")

		if err == nil || errors.Is(err, os.ErrNotExist) {
			break
		}

		log.Updates.Warn("Failed to remove old executable. Retrying in 1 second.", err)
		time.Sleep(1 * time.Second)
	}
}

func RelaunchSelf() error {
	attr := new(os.ProcAttr)
	attr.Files = []*os.File{os.Stdin, os.Stdout, os.Stderr}

	argv := os.Args

	log.Updates.Debug("Restarting installer", os.Args[0], "with args", argv)

	proc, err := os.StartProcess(os.Args[0], argv, attr)
	if err != nil {
		return fmt.Errorf("Failed to start new process: %w", err)
	}

	if err = proc.Release(); err != nil {
		return fmt.Errorf("Failed to release new process: %w", err)
	}

	os.Exit(0)
	return nil
}
