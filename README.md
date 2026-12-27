# Illegalcord Installer

Install [Illegalcord, a Discord Desktop client mod](https://github.com/ImHisako/Illegalcord)

Based on [Equilotl](https://github.com/Equicord/Equilotl). Installer executables and release packages are named `Illegalotl*` (`Illegalotl.exe` for the Windows GUI and `IllegalotlCli.exe` for the CLI).

## Usage

Choose the **Electron** or **Phoenix** tab in the GUI. The CLI accepts `--runtime electron` and `--runtime phoenix`. When both runtimes match a branch or folder, the CLI defaults to Electron.

- **Electron** downloads `desktop.asar` from [ImHisako/Illegalcord](https://github.com/ImHisako/Illegalcord/releases/latest).
- **Phoenix** installs the library bundled with the installer. The release workflow compiles [ImHisako/Illegalcord-2 on main](https://github.com/ImHisako/Illegalcord-2/tree/main) for Windows x64, Linux x64 and macOS ARM64. The Phoenix tab links to the included commit. **Repair** reinstalls that build. To get a newer build, update the installer or select a local build. OpenAsar is available only for Electron.

For a custom build or an installer without a bundled library, choose **Install local build**. For the CLI, set `ILLEGALCORD_PHOENIX_LIB` to the full path of a compatible library. The project keeps its original filename, `equicord.dll` on Windows, `libequicord.so` on Linux or `libequicord.dylib` on macOS.

Windows

| | X64 | ARM64 |
| --- | --- | --- |
| GUI | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/Illegalotl.exe) | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/Illegalotl-arm64.exe) |
| CLI | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/IllegalotlCli.exe) | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/IllegalotlCli-arm64.exe) |

macOS

Signed macOS packages are only published when Apple signing and notarization are configured. Otherwise, build from source.

Linux

| | X64 | ARM64 |
| --- | --- | --- |
| Combined GUI | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/Illegalotl) | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/Illegalotl-arm64) |
| X11 GUI | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/Illegalotl-x11) | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/Illegalotl-x11-arm64) |
| Wayland GUI | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/Illegalotl-wayland) | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/Illegalotl-wayland-arm64) |
| CLI | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/IllegalotlCli-linux) | [Download](https://github.com/ImHisako/IllegalcordInstaller/releases/latest/download/IllegalotlCli-linux-arm64) |


## Building from source

Use [Go](https://go.dev/doc/install) 1.27.3 or later. The native GUI and CLI both build with CGO disabled.

To include Phoenix in a local installer, build the library from [Illegalcord-2 main](https://github.com/ImHisako/Illegalcord-2/tree/main) using the `build-phoenix` job in the [release workflow](.github/workflows/release.yml) as a guide. Before building the Go executable, copy the library and its `commit.txt` into `installer/phoenix/bundle/<GOOS>-<GOARCH>/` for the target platform, for example `installer/phoenix/bundle/windows-amd64/`.

### Windows (PowerShell)

```powershell
$env:CGO_ENABLED = "0"
go install github.com/tc-hib/go-winres@v0.3.3
& "$(go env GOPATH)\bin\go-winres.exe" make --arch $(go env GOARCH)
go build -ldflags "-H=windowsgui" -o build/Illegalotl.exe .
go build -tags cli -o build/IllegalotlCli.exe .
```

### Linux and macOS

```sh
make GUI=1
make GUI=0
```

See the [release workflow](.github/workflows/release.yml) for platform-specific builds and signing options.

## Compatibility

Illegalcord currently uses the upstream `EQUICORD_USER_DATA_DIR`, `EQUICORD_DIRECTORY`, and `EQUICORD_DEV_INSTALL` variables, the `Equicord` data directory, and `equicord.asar`. These names are intentionally preserved. Client builds and installer updates are downloaded from the ImHisako repositories.

When upgrading from an installer named `Equilotl*`, download the new installer manually. Development scripts that download the installer must also use the `Illegalotl*` asset names.
