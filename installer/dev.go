package installer

import (
	"encoding/json"
	"equilotl/log"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	path "path/filepath"
	"strings"
)

func isIllegalcordCheckout(root string) bool {
	data, err := os.ReadFile(path.Join(root, "package.json"))
	var pkg struct {
		Name    string
		Scripts struct{ Build, GenerateIllegalcordPluginJson string }
	}
	if err != nil || json.Unmarshal(data, &pkg) != nil || pkg.Scripts.Build == "" {
		return false
	}
	// The fork still uses the upstream package name. Its plugin script distinguishes the two.
	return pkg.Name == "illegalcord" || (pkg.Name == "equicord" && pkg.Scripts.GenerateIllegalcordPluginJson != "")
}

func desktopBuilt(root string) bool {
	file := path.Join(root, "dist", "desktop", "patcher.js")
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() {
		return false
	}
	f, err := os.Open(file)
	if err != nil {
		return false
	}
	defer f.Close()
	header, err := io.ReadAll(io.LimitReader(f, 256))
	match := buildHash.FindIndex(header)
	return err == nil && match != nil && match[0] == 0
}

func (di *DiscordInstall) BuildDev(root string, pull bool) error {
	if root == "" || di.CheckInstall().DevRoot != root {
		return errors.New("The Illegalcord checkout changed. Refresh and try again.")
	}
	if os.Geteuid() == 0 {
		return errors.New("Run Illegalcord Installer as a normal user to build Illegalcord.")
	}
	if pull {
		if _, err := os.Stat(path.Join(root, ".git")); err != nil {
			return fmt.Errorf("Cannot open the Illegalcord Git checkout: %w", err)
		}
		status := exec.Command("git", "status", "--porcelain", "--untracked-files=normal", "--ignore-submodules=none")
		status.Dir = root
		changes, err := status.Output()
		if err != nil {
			return fmt.Errorf("Cannot check Git status in %s: %w", root, err)
		}
		if len(changes) != 0 {
			return errors.New("Commit or stash local changes and untracked files before pulling, or use Rebuild Illegalcord.")
		}
		log.App.Info("Pulling Illegalcord in", root)
		update := exec.Command("git", "pull", "--ff-only", "--no-rebase", "--no-autostash")
		update.Dir = root
		update.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
		if output, err := update.CombinedOutput(); err != nil {
			return fmt.Errorf("Git pull failed: %w\n%s", err, strings.TrimSpace(string(output)))
		}
		if !isIllegalcordCheckout(root) {
			return errors.New("The updated checkout is missing the Illegalcord build scripts.")
		}
	}
	cmd := exec.Command("pnpm", "run", "build")
	cmd.Dir = root
	log.App.Info("Building Illegalcord in", root)
	output, err := cmd.CombinedOutput()
	if err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return errors.New("Install pnpm and restart Illegalcord Installer.")
		}
		return fmt.Errorf("pnpm run build failed: %w\n%s", err, strings.TrimSpace(string(output[max(0, len(output)-4096):])))
	}
	if !desktopBuilt(root) {
		return errors.New("The build did not produce an Illegalcord desktop patcher.")
	}
	if !di.IsPatched {
		return di.Patch(NewDownload(), false)
	}
	return nil
}
