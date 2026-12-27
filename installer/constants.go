/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2023 Vendicated and Vencord contributors
 */

package installer

import (
	"equilotl/buildinfo"
)

const (
	clientProject    = "ImHisako/Illegalcord"
	installerProject = "ImHisako/IllegalcordInstaller"
	ClientRepo       = "https://github.com/" + clientProject
	InstallerRepo    = "https://github.com/" + installerProject
	SupportURL       = InstallerRepo + "/issues"

	releaseUrl          = "https://api.github.com/repos/" + clientProject + "/releases/latest"
	installerReleaseUrl = "https://api.github.com/repos/" + installerProject + "/releases/latest"
)

var userAgent = "IllegalcordInstaller/" + buildinfo.InstallerGitHash + " (" + InstallerRepo + ")"
