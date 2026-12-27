//go:build cli

package cli

import (
	"equilotl/installer"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRuntimeSelection(t *testing.T) {
	old := runtimeFilter
	t.Cleanup(func() { runtimeFilter = old })
	for _, dir := range []string{"app", "phoenix-1.2.3"} {
		root := t.TempDir()
		app := filepath.Join(root, dir)
		if err := os.Mkdir(app, 0755); err != nil {
			t.Fatal(err)
		}
		for file, body := range map[string]string{
			"discord-packaging.json": `{"runtime_executable":"fixture","channel":"stable"}`,
			"fixture":                "placeholder",
		} {
			if err := os.WriteFile(filepath.Join(app, file), []byte(body), 0644); err != nil {
				t.Fatal(err)
			}
		}
		found := installer.ParseCustomInstalls(root)
		if len(found) == 0 || !found[0].IsPhoenix() {
			t.Fatalf("did not find Phoenix in %s", dir)
		}
		phoenix := found[0]
		electron := &installer.DiscordInstall{Path: root, Branch: "stable"}
		for _, target := range []string{"", "electron", "phoenix"} {
			runtimeFilter = target
			got := cliInstalls([]*installer.DiscordInstall{phoenix, electron})
			if target == "" && (len(got) != 2 || got[0] != electron || got[1] != phoenix) {
				t.Fatal("default selection should list Electron first and keep Phoenix available")
			}
			if target != "" && (len(got) != 1 || got[0].IsPhoenix() != (target == "phoenix")) {
				t.Fatalf("wrong runtime selected for %s", target)
			}
		}
		item, _ := formatDiscordSelectItem(phoenix, 256, 256)
		if !strings.Contains(item.selected, "[Phoenix]") {
			t.Fatal("Phoenix must be identified in the CLI")
		}
	}
}
