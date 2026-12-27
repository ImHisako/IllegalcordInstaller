package phoenix

import (
	"encoding/json"
	"equilotl/installer/internal/appversion"
	"fmt"
	"os"
	path "path/filepath"
	"strings"
)

var BundledCommit string
var readBundle func() ([]byte, error)

func BundledLibrary() ([]byte, error) {
	if BundledCommit == "" || readBundle == nil {
		return nil, fmt.Errorf("this installer has no bundled Illegalcord-2 build. Select a local build or set ILLEGALCORD_PHOENIX_LIB to the path of %s", LibName)
	}
	return readBundle()
}

func ParseApp(dir string) (exe, channel string) {
	b, err := os.ReadFile(path.Join(dir, "discord-packaging.json"))
	if err != nil {
		return "", ""
	}
	var packaging struct {
		Channel           string `json:"channel"`
		RuntimeExecutable string `json:"runtime_executable"`
	}
	if json.Unmarshal(b, &packaging) != nil || packaging.RuntimeExecutable == "" {
		return "", ""
	}
	exe = path.Join(dir, packaging.RuntimeExecutable)
	if strings.HasSuffix(exe, ".app") {
		exe = path.Join(exe, "Contents", "MacOS", strings.TrimSuffix(path.Base(exe), ".app"))
	}
	if _, err := os.Stat(exe); err != nil {
		return "", ""
	}
	return exe, packaging.Channel
}

func Find(root string) (dir, exe string) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return "", ""
	}

	var latestVer []int
	for _, e := range entries {
		if !e.IsDir() || !strings.HasPrefix(e.Name(), "phoenix-") {
			continue
		}
		ver := appversion.Parse(strings.TrimPrefix(e.Name(), "phoenix-"))
		if ver == nil || (exe != "" && appversion.Compare(ver, latestVer) <= 0) {
			continue
		}
		candidate := path.Join(root, e.Name())
		if runtime, _ := ParseApp(candidate); runtime != "" {
			dir, exe = candidate, runtime
			latestVer = ver
		}
	}
	return dir, exe
}
