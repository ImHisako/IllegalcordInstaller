/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2023 Vendicated and Vencord contributors
 */

package installer

import (
	"bytes"
	"encoding/json"
	"equilotl/installer/phoenix"
	"equilotl/log"
	"errors"
	"fmt"
	"os"
	"os/exec"
	path "path/filepath"
	"strings"
)

var baseDir string

var FilesDirErr error
var patcher string

func init() {
	if dir := os.Getenv("EQUICORD_USER_DATA_DIR"); dir != "" {
		log.Files.Debug("Using EQUICORD_USER_DATA_DIR")
		baseDir = dir
	} else if dir = os.Getenv("DISCORD_USER_DATA_DIR"); dir != "" {
		log.Files.Debug("Using DISCORD_USER_DATA_DIR/../EquicordData")
		baseDir = path.Join(dir, "..", "EquicordData")
	} else {
		log.Files.Debug("Using UserConfig")
		configDir, err := os.UserConfigDir()
		log.FatalIfErr(err)
		baseDir = path.Join(configDir, "Equicord")
	}
	patcher = os.Getenv("EQUICORD_DIRECTORY")
	if patcher != "" {
		return
	}
	patcher = path.Join(baseDir, "equicord.asar")
	if !existsFile(baseDir) {
		FilesDirErr = os.MkdirAll(baseDir, 0755)
		if FilesDirErr != nil {
			log.Files.Error("Failed to create", baseDir, FilesDirErr)
		} else {
			FilesDirErr = fixOwnership(baseDir)
		}
	}

}

//region Patch

func patchAppAsar(dir string) (err error) {
	appAsar := path.Join(dir, "app.asar")
	_appAsar := path.Join(dir, "_app.asar")

	var renamesDone [][]string
	defer func() {
		if err != nil && len(renamesDone) > 0 {
			log.Patch.Error("Failed to patch. Undoing partial patch")
			for _, rename := range renamesDone {
				if innerErr := os.Rename(rename[1], rename[0]); innerErr != nil {
					log.Patch.Error("Failed to undo partial patch. This install is probably bricked.", innerErr)
				} else {
					log.Patch.Info("Successfully undid all changes")
				}
			}
		}
	}()

	log.Patch.Debug("Renaming", appAsar, "to", _appAsar)
	if err := os.Rename(appAsar, _appAsar); err != nil {
		err = checkSharingViolation(err)
		log.Patch.Error(err.Error())
		return err
	}
	renamesDone = append(renamesDone, []string{appAsar, _appAsar})

	log.Patch.Debug("Writing custom app.asar to", appAsar)
	if err := writeAppAsar(appAsar, patcher); err != nil {
		return err
	}

	return nil
}

type DownloadError struct{ error }

func (e DownloadError) Unwrap() error {
	return e.error
}

func (d *Download) UpdateBuilds() error {
	if err := d.installLatestBuilds(); err != nil {
		return DownloadError{err}
	}
	return nil
}

func HasPhoenixLibrary() bool {
	return phoenix.BundledCommit != "" || os.Getenv("ILLEGALCORD_PHOENIX_LIB") != ""
}

func phoenixLibrary(file string) ([]byte, error) {
	var lib []byte
	var err error
	if file == "" {
		lib, err = phoenix.BundledLibrary()
	} else {
		if path.Base(file) != phoenix.LibName {
			return nil, fmt.Errorf("select %s built from %s", phoenix.LibName, phoenixProject)
		}
		lib, err = os.ReadFile(file)
	}
	if err != nil {
		return nil, err
	}
	if len(lib) == 0 {
		return nil, fmt.Errorf("%s is empty", phoenix.LibName)
	}
	return lib, nil
}

func (di *DiscordInstall) InstallPhoenix(d *Download, file string) error {
	if !di.IsPhoenix() {
		return errors.New("select a Discord Phoenix installation")
	}
	lib, err := phoenixLibrary(file)
	if err != nil {
		return err
	}
	if err = d.beginApply(); err != nil {
		return err
	}
	preparePatch(di)
	if err = phoenix.Install(di.phoenixExe, lib); err != nil {
		return checkSharingViolation(err)
	}
	di.IsPatched = true
	return nil
}

func (di *DiscordInstall) Patch(download *Download, repair bool) error {
	if di.IsPhoenix() {
		return di.InstallPhoenix(download, os.Getenv("ILLEGALCORD_PHOENIX_LIB"))
	}
	if IsDevInstall && !isIllegalcordCheckout(path.Dir(path.Dir(patcher))) {
		return errors.New("Select an Illegalcord checkout to install a development build.")
	}
	// A fresh install must not reuse a different client's archive in the shared data directory.
	if !IsDevInstall && (!di.IsPatched || repair || LatestHash != InstalledHash || !BuildsComplete()) {
		if err := download.UpdateBuilds(); err != nil {
			return err
		}
	} else if err := download.beginApply(); err != nil {
		return err
	}

	log.Patch.Info("Patching " + di.Path + "...")
	preparePatch(di)

	if err := di.withQuarantinePreserved(di.injectIllegalcord); err != nil {
		return err
	}

	log.Patch.Info("Successfully patched", di.Path)
	return nil
}

func (di *DiscordInstall) injectIllegalcord() error {
	if di.IsPatched {
		log.Patch.Info(di.Path, "is already patched. Unpatching first...")
		if err := di.Unpatch(); err != nil {
			if errors.Is(err, os.ErrPermission) {
				return err
			}
			return errors.New("patch: Failed to unpatch already patched install '" + di.Path + "':\n" + err.Error())
		}
	}

	if err := patchAppAsar(di.resourcesPath); err != nil {
		return err
	}

	di.IsPatched = true

	if di.IsFlatpak {
		name := getFlatpakAppId(di.Path)

		log.Patch.Debug("Granting Flatpak access to", patcher)

		isSystemFlatpak := strings.HasPrefix(di.Path, "/var")
		var args []string
		if !isSystemFlatpak {
			args = append(args, "--user")
		}
		args = append(args, "override", name, "--filesystem="+patcher)
		fullCmd := "flatpak " + strings.Join(args, " ")

		log.Patch.Debug("Running", fullCmd)

		var err error
		if !isSystemFlatpak && os.Getuid() == 0 {
			// We are operating on a user flatpak but are root
			actualUser := os.Getenv("SUDO_USER")
			log.Patch.Debug("This is a user install but we are root. Using su to run as", actualUser)
			cmd := exec.Command("su", "-", actualUser, "-c", "sh", "-c", fullCmd)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			err = cmd.Run()
		} else {
			cmd := exec.Command("flatpak", args...)
			cmd.Stdout = os.Stdout
			cmd.Stderr = os.Stderr
			err = cmd.Run()
		}
		if err != nil {
			return errors.New("Failed to grant Discord Flatpak access to " + patcher + ": " + err.Error())
		}
	}
	return nil
}

//endregion

// region Unpatch

func isEquicordLoaderAppAsar(appAsar string) (bool, error) {
	stat, err := os.Stat(appAsar)
	if err != nil {
		return false, err
	}
	if stat.IsDir() {
		// Older installers used an unpacked loader directory named app.asar.
		// Verify it before allowing unpatch to replace it with the original archive.
		manifest, err := os.ReadFile(path.Join(appAsar, "package.json"))
		if err != nil {
			return false, err
		}
		var pkg struct {
			Name string `json:"name"`
			Main string `json:"main"`
		}
		if err := json.Unmarshal(manifest, &pkg); err != nil {
			return false, fmt.Errorf("Cannot recognize the app.asar directory; the Discord backup was preserved: %w", err)
		}
		if pkg.Name != "discord" || pkg.Main != "index.js" {
			return false, errors.New("Unrecognized app.asar directory. The Discord backup was preserved")
		}
		index, err := os.ReadFile(path.Join(appAsar, "index.js"))
		if err != nil {
			return false, err
		}
		if !bytes.Contains(index, []byte("require(")) {
			return false, errors.New("Unrecognized app.asar directory loader. The Discord backup was preserved")
		}
		return true, nil
	}
	if stat.Size() > 128*1024 {
		return false, nil
	}
	b, err := os.ReadFile(appAsar)
	if err != nil {
		return false, err
	}
	return bytes.Contains(b, []byte(packageJson)) && bytes.Contains(b, []byte("require(")), nil
}

func cleanupDesyncedPatchedInstall(dir string) (bool, error) {
	appAsar := path.Join(dir, "app.asar")
	_appAsar := path.Join(dir, "_app.asar")

	isLoader, err := isEquicordLoaderAppAsar(appAsar)
	if err != nil {
		return false, err
	}
	if isLoader {
		return false, nil
	}

	log.Patch.Warn("Detected a patched install with a non-Illegalcord app.asar. Discord was likely updated while patched; removing stale _app.asar")

	if err = os.Remove(_appAsar); err != nil {
		return false, checkSharingViolation(err)
	}
	return true, nil
}

func unpatchAppAsar(dir string) (errOut error) {
	appAsar := path.Join(dir, "app.asar")
	appAsarTmp := path.Join(dir, "app.asar.tmp")
	_appAsar := path.Join(dir, "_app.asar")

	cleanedUp, err := cleanupDesyncedPatchedInstall(dir)
	if err != nil {
		log.Patch.Error(err.Error())
		return err
	}
	if cleanedUp {
		return nil
	}

	var renamesDone [][]string
	defer func() {
		if errOut != nil && len(renamesDone) > 0 {
			log.Patch.Error("Failed to unpatch. Undoing partial unpatch")
			for _, rename := range renamesDone {
				if innerErr := os.Rename(rename[1], rename[0]); innerErr != nil {
					log.Patch.Error("Failed to undo partial unpatch. This install is probably bricked.", innerErr)
				} else {
					log.Patch.Info("Successfully undid all changes")
				}
			}
		} else if errOut == nil {
			if innerErr := os.RemoveAll(appAsarTmp); innerErr != nil {
				log.Patch.Warn("Failed to delete the temporary app.asar backup:", innerErr)
			}
		}
	}()

	log.Patch.Debug("Deleting", appAsar)
	if err := os.Rename(appAsar, appAsarTmp); err != nil {
		err = checkSharingViolation(err)
		log.Patch.Error(err.Error())
		errOut = err
		return
	}
	renamesDone = append(renamesDone, []string{appAsar, appAsarTmp})

	log.Patch.Debug("Renaming", _appAsar, "to", appAsar)
	if err := os.Rename(_appAsar, appAsar); err != nil {
		err = checkSharingViolation(err)
		log.Patch.Error(err.Error())
		errOut = err
		return
	}
	renamesDone = append(renamesDone, []string{_appAsar, appAsar})
	return
}

func (di *DiscordInstall) Unpatch() error {
	if di.IsPhoenix() && !di.IsPatched {
		return errors.New("this Discord Phoenix installation is not patched")
	}
	log.Patch.Info("Unpatching " + di.Path + "...")

	preparePatch(di)

	if di.IsPhoenix() {
		if err := phoenix.Uninstall(di.phoenixExe); err != nil {
			return checkSharingViolation(err)
		}
	} else if err := unpatchAppAsar(di.resourcesPath); err != nil {
		return err
	}

	log.Patch.Info("Successfully unpatched", di.Path)
	di.IsPatched = false
	return nil
}

//endregion
