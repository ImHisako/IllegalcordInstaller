package installer

import (
	"bytes"
	"encoding/json"
	"equilotl/installer/phoenix"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReleaseSources(t *testing.T) {
	if releaseUrl != "https://api.github.com/repos/ImHisako/Illegalcord/releases/latest" {
		t.Fatalf("unexpected client release source %q", releaseUrl)
	}
	if phoenixReleaseURL != "https://api.github.com/repos/ImHisako/Illegalcord-2/releases/tags/devbuild" {
		t.Fatalf("unexpected Phoenix release source %q", phoenixReleaseURL)
	}
	if installerReleaseUrl != "https://api.github.com/repos/ImHisako/IllegalcordInstaller/releases/latest" {
		t.Fatalf("unexpected installer release source %q", installerReleaseUrl)
	}
}

type releaseTransport func(*http.Request) (*http.Response, error)

func (f releaseTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func TestPhoenixLibrary(t *testing.T) {
	oldClient := httpClient
	t.Cleanup(func() { httpClient = oldClient })
	const payload = "Phoenix library fixture"
	want := "https://github.com/ImHisako/Illegalcord-2/releases/download/devbuild/" + phoenix.LibName
	source := want
	requests := 0
	httpClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		requests++
		w := httptest.NewRecorder()
		switch r.URL.String() {
		case phoenixReleaseURL:
			json.NewEncoder(w).Encode(githubRelease{TagName: "devbuild", Assets: []releaseAsset{
				{Name: "desktop.asar", DownloadURL: "https://example.invalid/desktop.asar"},
				{Name: phoenix.LibName, DownloadURL: source, Size: int64(len(payload))},
			}})
		case want:
			fmt.Fprint(w, payload)
		default:
			t.Fatalf("unexpected download %q", r.URL)
		}
		return w.Result(), nil
	})}
	got, err := NewDownload().phoenixLibrary("")
	if err != nil || string(got) != payload || requests != 2 {
		t.Fatalf("bad Phoenix download: %q, requests %d, %v", got, requests, err)
	}
	source = "https://example.invalid/releases/download/devbuild/" + phoenix.LibName
	if _, err := NewDownload().phoenixLibrary(""); err == nil || requests != 3 {
		t.Fatal("accepted a different repository for the Phoenix asset")
	}
	local := filepath.Join(t.TempDir(), phoenix.LibName)
	writeTestFile(t, local, []byte("local"))
	got, err = NewDownload().phoenixLibrary(local)
	if err != nil || string(got) != "local" || requests != 3 {
		t.Fatalf("bad local library: %q, requests %d, %v", got, requests, err)
	}
}

func TestPhoenixMissingRelease(t *testing.T) {
	t.Setenv("ILLEGALCORD_PHOENIX_LIB", "")
	oldClient := httpClient
	t.Cleanup(func() { httpClient = oldClient })
	requests := 0
	httpClient = &http.Client{Transport: releaseTransport(func(r *http.Request) (*http.Response, error) {
		requests++
		if r.URL.String() != phoenixReleaseURL {
			t.Fatalf("unexpected fallback %q", r.URL)
		}
		w := httptest.NewRecorder()
		w.WriteHeader(http.StatusNotFound)
		return w.Result(), nil
	})}
	exe := filepath.Join(t.TempDir(), "phoenix")
	writeTestFile(t, exe, []byte("original"))
	di := DiscordInstall{phoenixExe: exe}
	for _, repair := range []bool{false, true} {
		d := NewDownload()
		if err := di.Patch(d, repair); err == nil || !strings.Contains(err.Error(), "ImHisako/Illegalcord-2") || !d.CanCancel() {
			t.Fatalf("expected missing devbuild before applying, got %v", err)
		}
	}
	if requests != 2 || di.IsPatched {
		t.Fatalf("unexpected fallback or change: requests %d, patched %t", requests, di.IsPatched)
	}
	assertTestFile(t, exe, []byte("original"))
}

func TestIllegalcordDevInstall(t *testing.T) {
	oldPatcher, oldDev := patcher, IsDevInstall
	t.Cleanup(func() { patcher, IsDevInstall = oldPatcher, oldDev })
	root := t.TempDir()
	patcher = filepath.Join(root, "dist", "desktop")
	IsDevInstall = true
	if err := os.MkdirAll(patcher, 0755); err != nil {
		t.Fatal(err)
	}
	di := DiscordInstall{}
	manifest := filepath.Join(root, "package.json")
	writeTestFile(t, manifest, []byte(`{"name":"equicord","scripts":{"build":"build"}}`))
	if di.CheckInstall().DevRoot != "" {
		t.Fatal("an upstream checkout was offered for rebuild")
	}
	writeTestFile(t, manifest, []byte(`{"name":"equicord","scripts":{"build":"build","generateIllegalcordPluginJson":"generate"}}`))
	if health := di.CheckInstall(); health.DevRoot != root || !health.NeedsBuild {
		t.Fatalf("missing Illegalcord build not detected: %+v", health)
	}
	for _, banner := range []string{"// Equicord abc123", "// Illegalcord abc123"} {
		writeTestFile(t, filepath.Join(patcher, "patcher.js"), []byte(banner))
		if health := di.CheckInstall(); health.DevRoot != root || health.NeedsBuild || health.Issue != "" {
			t.Fatalf("Illegalcord build %q not recognized: %+v", banner, health)
		}
	}
}

func TestInstallerDownloadLinks(t *testing.T) {
	for _, tc := range []struct {
		os, arch string
		cli      bool
		asset    string
	}{
		{"windows", "amd64", false, "Illegalotl.exe"},
		{"windows", "amd64", true, "IllegalotlCli.exe"},
		{"windows", "arm64", false, "Illegalotl-arm64.exe"},
		{"windows", "arm64", true, "IllegalotlCli-arm64.exe"},
		{"linux", "amd64", false, "Illegalotl"},
		{"linux", "amd64", true, "IllegalotlCli-linux"},
		{"linux", "arm64", false, "Illegalotl-arm64"},
		{"linux", "arm64", true, "IllegalotlCli-linux-arm64"},
		{"darwin", "amd64", false, "Illegalotl-x64.dmg"},
		{"darwin", "amd64", true, "IllegalotlCli-x64"},
		{"darwin", "arm64", false, "Illegalotl-arm64.dmg"},
		{"darwin", "arm64", true, "IllegalotlCli-arm64"},
		{"linux", "386", true, ""},
		{"freebsd", "amd64", true, ""},
	} {
		t.Run(fmt.Sprintf("%s/%s/cli=%t", tc.os, tc.arch, tc.cli), func(t *testing.T) {
			want := ""
			if tc.asset != "" {
				want = "https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/" + tc.asset
			}
			if got := installerDownloadLink(tc.os, tc.arch, tc.cli); got != want {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestReleaseHTTPFailures(t *testing.T) {
	for _, status := range []int{401, 403, 404, 429, 500} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(status)
				fmt.Fprint(w, `{"message":"release unavailable"}`)
			}))
			defer server.Close()
			if _, err := getGithubRelease(server.URL); err == nil {
				t.Fatal("HTTP error was accepted as a release")
			}
		})
	}
}

func TestDownloadAndPatchRoundTrip(t *testing.T) {
	oldRelease, oldDir, oldDev := releaseData, patcher, IsDevInstall
	oldInstalled, oldLatest := InstalledHash, LatestHash
	t.Cleanup(func() {
		releaseData, patcher, IsDevInstall = oldRelease, oldDir, oldDev
		InstalledHash, LatestHash = oldInstalled, oldLatest
	})
	dir := t.TempDir()
	patcher = filepath.Join(dir, "equicord.asar")
	IsDevInstall = false
	LatestHash = "abc123"
	payload := "// Equicord abc123\n// Illegalcord desktop fixture"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/release":
			if r.UserAgent() != userAgent || !strings.HasPrefix(r.UserAgent(), "IllegalcordInstaller/") {
				t.Error("release request is missing Illegalcord identification")
			}
			json.NewEncoder(w).Encode(map[string]any{
				"name": "Build abc123", "tag_name": "dev",
				"assets": []map[string]string{{"name": "desktop.asar", "browser_download_url": "http://" + r.Host + "/desktop.asar"}},
			})
		case "/desktop.asar":
			// Exercise a chunked response without Content-Length.
			w.(http.Flusher).Flush()
			fmt.Fprint(w, payload)
		case "/incomplete":
			w.Header().Set("Content-Length", "100")
			fmt.Fprint(w, "partial download")
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	release, err := getGithubRelease(server.URL + "/release")
	if err != nil {
		t.Fatal(err)
	}
	releaseData = *release
	if err := NewDownload().installLatestBuilds(); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(patcher)
	if err != nil || string(data) != payload || InstalledHash != LatestHash {
		t.Fatalf("download mismatch: %q, %v, hash %q", data, err, InstalledHash)
	}
	original := []byte("Original Discord archive fixture")
	appAsar := filepath.Join(dir, "app.asar")
	if err := os.WriteFile(appAsar, original, 0644); err != nil {
		t.Fatal(err)
	}
	if err := patchAppAsar(dir); err != nil {
		t.Fatal(err)
	}
	if loader, err := isEquicordLoaderAppAsar(appAsar); err != nil || !loader {
		t.Fatalf("Illegalcord loader was not recognized: %v", err)
	}
	data, err = os.ReadFile(appAsar)
	if err != nil || !bytes.Contains(data, []byte("equicord.asar")) {
		t.Fatalf("loader does not reference the downloaded archive: %v", err)
	}
	if err := unpatchAppAsar(dir); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(appAsar)
	if err != nil || !bytes.Equal(data, original) {
		t.Fatalf("uninstall did not restore Discord: %q, %v", data, err)
	}
	for _, endpoint := range []string{"/missing", "/incomplete"} {
		releaseData.Assets[0].DownloadURL = server.URL + endpoint
		if err := NewDownload().installLatestBuilds(); err == nil {
			t.Fatalf("invalid asset at %s was accepted", endpoint)
		}
		data, err = os.ReadFile(patcher)
		if err != nil || string(data) != payload {
			t.Fatalf("failed download from %s overwrote the installed client", endpoint)
		}
	}
}
