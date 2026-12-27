//go:build (windows && amd64) || (linux && amd64) || (darwin && arm64)

package phoenix

import (
	"embed"
	"io/fs"
	"runtime"
	"strings"
)

//go:embed bundle
var files embed.FS

func init() {
	const dir = "bundle/" + runtime.GOOS + "-" + runtime.GOARCH + "/"
	commit, err := files.ReadFile(dir + "commit.txt")
	if err != nil {
		return
	}
	info, err := fs.Stat(files, dir+LibName)
	if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
		return
	}
	BundledCommit = strings.TrimSpace(string(commit))
	readBundle = func() ([]byte, error) { return files.ReadFile(dir + LibName) }
}
