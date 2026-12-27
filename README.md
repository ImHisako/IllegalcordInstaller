# Illegalcord Installer

Install [Illegalcord, a Discord Desktop client mod](https://github.com/ImHisako/Illegalcord)

Based on [Equilotl](https://github.com/Equicord/Equilotl). Installer executables and release packages are named `Illegalotl*` (`Illegalotl.exe` for the Windows GUI and `IllegalotlCli.exe` for the CLI).

## Usage

Select a Discord **Electron** installation. The Phoenix tab shows detected installations for reference. Illegalcord does not currently publish a Phoenix library.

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
