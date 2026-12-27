//go:build !cli

/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2023 Vendicated and Vencord contributors
 */

package gui

import (
	"equilotl/installer"
	"equilotl/installer/phoenix"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

type action string

const (
	build           action = "Build Illegalcord"
	rebuild         action = "Rebuild Illegalcord"
	pullRebuild     action = "Pull & Rebuild"
	install         action = "Install Illegalcord"
	installLocal    action = "Install local build"
	update          action = "Update Illegalcord"
	repair          action = "Repair Illegalcord"
	uninstall       action = "Uninstall Illegalcord"
	installOpenAsar action = "Install OpenAsar"
	removeOpenAsar  action = "Uninstall OpenAsar"
)

func (a *app) busy() bool {
	return a.operation.Get() != nil
}

func (a *app) actions() {
	d := a.selected.Get()
	if d == nil {
		return
	}

	info := a.release.Get()
	health := a.health[d].Get()
	if health == nil {
		return
	}
	issue := health.Issue
	outdated := !d.IsPhoenix() && health.DevRoot == "" && info.ready && info.failure == "" && !installer.IsDevInstall && info.installed != info.latest
	if issue != "" {
		ui.Row().Style(s.Gap(8), s.TextColor(yellow)).Children(func() {
			icon("warning", 20)
			ui.Text(issue).Style(small, s.MinWidth(0))
		})
	}

	add := func(kind action, glyph, tip string) ui.Element {
		b := iconButton(glyph, string(kind), func() { a.perform(kind) }).Style(s.Height(48))
		if !d.IsPhoenix() && (kind == install || kind == repair || kind == update) {
			if info.failure != "" {
				tip = "Retry fetching the Illegalcord release from GitHub first"
			} else if !info.ready {
				tip = "Waiting for the latest Illegalcord release..."
			}
			b.Disabled(!info.ready || info.failure != "")
		}
		if kind == uninstall || kind == removeOpenAsar {
			b.Style(s.TextColor(red), s.BorderColor(red.Alpha(0.5)), s.Hover(s.Background(bgRed)))
		}
		return b.Tooltip(tip)
	}

	ui.Row().Style(s.Gap(10), s.Wrap(true)).Children(func() {
		var primary ui.Element
		switch {
		case d.IsPhoenix() && !installer.HasPhoenixLibrary():
			primary = add(installLocal, "folder_open", "Select "+phoenix.LibName+" built from ImHisako/Illegalcord-2")
		case d.IsPhoenix() && d.IsPatched:
			primary = add(repair, "build", "Reinstall the included Illegalcord-2 build")
		case d.IsPhoenix():
			primary = add(install, "extension", "Install the included Illegalcord-2 build")
		case health.DevRoot != "" && (!d.IsPatched || health.NeedsBuild):
			primary = add(build, "build", "Build Illegalcord from "+health.DevRoot)
		case health.DevRoot != "":
			primary = add(rebuild, "build", "Rebuild Illegalcord from "+health.DevRoot)
		case !d.IsPatched:
			primary = add(install, "file_download", "Install Illegalcord on "+d.DisplayName())
		case issue != "" || !outdated:
			primary = add(repair, "build", "Reinstall Illegalcord and repair the Discord loader")
		default:
			primary = add(update, "file_download", "Download the latest build shared by all Illegalcord installs")
			add(repair, "build", "Download a fresh copy and repair the Discord loader")
		}
		primary.Style(
			filledButton(green),
			s.Disabled(s.Background(bg3), s.TextColor(grey2)),
		)
		if health.DevRoot != "" {
			add(pullRebuild, "file_download", "Fast-forward the current branch and rebuild Illegalcord")
		}
		if d.IsPhoenix() && installer.HasPhoenixLibrary() {
			add(installLocal, "folder_open", "Select "+phoenix.LibName+" built from ImHisako/Illegalcord-2")
		}
		if d.IsPatched {
			add(uninstall, "delete", "Remove Illegalcord from "+d.DisplayName())
		}
		if issue != "" {
			iconButton("bug_report", "Troubleshoot", func() {
				a.dialog.Set(&dialog{
					title:   d.DisplayName() + " needs repair",
					color:   yellow,
					message: issue + "\n\nRepair reinstalls Illegalcord without deleting your settings or themes.",
					support: supportURL,
					extra: func() {
						a.copyDiagnosticsButton(d, "Checking installation", issue, nil)
					},
				})
			}).Style(s.Height(48))
		}
		ui.Spacer()
		if d.IsPhoenix() {
			return
		}
		if d.IsOpenAsar() {
			add(removeOpenAsar, "delete", "Restore Discord's original app.asar")
		} else {
			add(installOpenAsar, "extension", "Replace Discord's app.asar with OpenAsar").Style(s.TextColor(aqua))
		}
	})
}

func (kind action) availableFor(d *installer.DiscordInstall) bool {
	if d.IsPhoenix() {
		return kind == install || kind == installLocal || (d.IsPatched && (kind == repair || kind == uninstall))
	}
	switch kind {
	case installLocal:
		return false
	case update, uninstall:
		return d.IsPatched
	case installOpenAsar:
		return !d.IsOpenAsar()
	case removeOpenAsar:
		return d.IsOpenAsar()
	default:
		return true
	}
}

func (a *app) perform(kind action) {
	if a.busy() {
		return
	}
	selected := a.selected.Peek()
	if selected == nil {
		return
	}
	health := a.health[selected].Peek()
	if health == nil {
		return
	}
	choice := a.refresh()
	if choice == nil {
		ui.Current().Toast("Discord installation no longer found. Select another installation.")
		return
	}
	if !kind.availableFor(choice) {
		ui.Current().Toast("Discord changed on disk. Check the refreshed installation before continuing.")
		return
	}
	if !choice.IsPhoenix() && (kind == install || kind == repair) && installer.CheckScuffedInstall() {
		a.brokenInstall()
		return
	}
	if kind == installOpenAsar && !a.acceptedOpenAsar {
		a.confirmOpenAsar()
		return
	}

	// Patch a private copy while the list still shows the current install.
	target := *choice
	var op operation
	var work func() error
	var localFile string
	switch kind {
	case build, rebuild, pullRebuild:
		op.stage = "Building Illegalcord"
		if kind == pullRebuild {
			op.stage = "Pulling and rebuilding Illegalcord"
		}
		work = func() error { return target.BuildDev(health.DevRoot, kind == pullRebuild) }
	case install, repair:
		if target.IsPhoenix() {
			op.stage = "Installing Illegalcord-2 for Phoenix"
			work = func() error { return target.Patch(installer.NewDownload(), kind == repair) }
		} else {
			op.stage = "Patching " + target.DisplayName()
			op.downloadLabel = "Downloading Illegalcord"
			work = func() error { return target.Patch(op.download, kind == repair) }
		}
	case installLocal:
		files, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
			Parent: mygo.CurrentWindow(),
			Title:  "Select " + phoenix.LibName + " from your Illegalcord-2 build",
		})
		if err != nil {
			a.failure("Could not select the Phoenix library", "Select a local Illegalcord-2 build.", err)
			return
		}
		if len(files) == 0 {
			return
		}
		op.stage = "Installing local Illegalcord-2 build"
		localFile = files[0]
		work = func() error { return target.InstallPhoenix(installer.NewDownload(), localFile) }
	case update:
		op.stage = "Updating Illegalcord"
		op.downloadLabel = "Downloading Illegalcord"
		work = func() error { return op.download.UpdateBuilds() }
	case uninstall:
		op.stage = "Removing Illegalcord from " + target.DisplayName()
		work = target.Unpatch
	case installOpenAsar:
		op.stage = "Installing OpenAsar"
		op.downloadLabel = "Downloading OpenAsar"
		work = func() error { return target.InstallOpenAsar(op.download) }
	case removeOpenAsar:
		op.stage = "Restoring Discord's original app.asar"
		work = target.UninstallOpenAsar
	}

	done := func(err error) {
		a.refresh()
		if !target.IsPhoenix() && (kind == install || kind == repair || kind == update) {
			info := a.release.Peek()
			info.installed = installer.InstalledHash
			a.release.Set(info)
		}
		if err != nil {
			a.actionError(choice, kind, err)
			return
		}
		a.postAction(&target, kind)
	}
	if kind == installLocal {
		a.dialog.Set(&dialog{
			title:     "Install this local build?",
			color:     blue,
			message:   "Discord Phoenix will load the following library. Only install a build you trust.\n\n" + localFile,
			confirm:   "Install",
			cancel:    "Cancel",
			onConfirm: func() { a.run(&op, work, done) },
		})
		return
	}
	if kind == build || kind == rebuild || kind == pullRebuild {
		message := "Run pnpm run build in " + health.DevRoot + "?"
		if kind == pullRebuild {
			message = "Fast-forward the current branch in " + health.DevRoot + " and run pnpm run build?"
		}
		a.dialog.Set(&dialog{
			title:     string(kind) + "?",
			color:     blue,
			message:   message,
			confirm:   string(kind),
			cancel:    "Cancel",
			onConfirm: func() { a.run(&op, work, done) },
		})
		return
	}
	a.run(&op, work, done)
}
