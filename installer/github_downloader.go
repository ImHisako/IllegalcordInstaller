/*
 * SPDX-License-Identifier: GPL-3.0
 * Vencord Installer, a cross platform gui/cli app for installing Vencord
 * Copyright (c) 2023 Vendicated and Vencord contributors
 */

package installer

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	path "path/filepath"
	"regexp"

	"equilotl/log"
)

type githubRelease struct {
	Name    string         `json:"name"`
	TagName string         `json:"tag_name"`
	Assets  []releaseAsset `json:"assets"`
}

type releaseAsset struct {
	Name        string `json:"name"`
	DownloadURL string `json:"browser_download_url"`
	Size        int64  `json:"size"`
}

var releaseData githubRelease

var InstalledHash = "None"
var LatestHash = "Unknown"
var IsDevInstall bool

func getGithubRelease(url string) (*githubRelease, error) {
	log.Updates.Debug("Fetching", url)

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		log.Updates.Error("Failed to create request:", err)
		return nil, err
	}

	req.Header.Set("User-Agent", userAgent)

	res, err := httpClient.Do(req)
	if err != nil {
		log.Updates.Error("Failed to send request:", err)
		return nil, err
	}

	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		err = errors.New(res.Status)
		log.Updates.Error(url, "returned", err)
		return nil, err
	}

	var data githubRelease

	if err = json.NewDecoder(res.Body).Decode(&data); err != nil {
		log.Updates.Error("Failed to decode GitHub response:", err)
		return nil, err
	}

	return &data, nil
}

func FetchGithubRelease() <-chan error {
	done := make(chan error, 1)
	go func() {
		data, err := getGithubRelease(releaseUrl)
		if err != nil {
			done <- err
			return
		}

		releaseData = *data

		for _, asset := range data.Assets {
			if asset.Name != "preload.js" {
				continue
			}
			req, err := http.NewRequest(http.MethodGet, asset.DownloadURL, nil)
			if err != nil {
				done <- err
				return
			}
			req.Header.Set("User-Agent", userAgent)
			res, err := httpClient.Do(req)
			if err != nil {
				done <- err
				return
			}
			defer res.Body.Close()
			if res.StatusCode != http.StatusOK {
				done <- errors.New(res.Status)
				return
			}
			b, err := io.ReadAll(io.LimitReader(res.Body, 1024))
			if err != nil {
				done <- err
				return
			}
			if match := buildHash.FindSubmatch(b); match != nil {
				LatestHash = string(match[1])
			}
			break
		}
		log.Updates.Debug("Latest Illegalcord build:", LatestHash, "Installed:", InstalledHash)
		done <- nil
	}()
	return done
}

func InitGithubDownloader() <-chan error {
	IsDevInstall = os.Getenv("EQUICORD_DEV_INSTALL") == "1"
	log.Updates.Debug("Dev install:", IsDevInstall)
	if IsDevInstall {
		done := make(chan error, 1)
		done <- nil
		return done
	}

	readInstalledHash()
	return FetchGithubRelease()
}

// Illegalcord's build script still emits the upstream banner.
var buildHash = regexp.MustCompile("// (?:Illegalcord|Equicord) ([a-zA-Z0-9_]+)")

func readInstalledHash() {
	file := patcher
	if info, err := os.Stat(file); err == nil && info.IsDir() {
		file = path.Join(file, "main.js")
	}
	b, err := os.ReadFile(file)
	if err == nil {
		if match := buildHash.FindSubmatch(b); match != nil {
			InstalledHash = string(match[1])
		}
	}
}

func BuildsComplete() bool {
	info, err := os.Stat(patcher)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

func (d *Download) downloadAsset(dir string, release *githubRelease, name string) (string, error) {
	for _, asset := range release.Assets {
		if asset.Name != name {
			continue
		}
		file, err := os.CreateTemp(dir, ".illegalcord-*")
		if err != nil {
			return "", err
		}
		err = d.fetch(asset.DownloadURL, file, asset.Size)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			os.Remove(file.Name())
			return "", err
		}
		return file.Name(), nil
	}
	return "", fmt.Errorf("release is missing %s", name)
}

func (d *Download) installLatestBuilds() error {
	tmp, err := d.downloadAsset(path.Dir(patcher), &releaseData, "desktop.asar")
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	if err = d.beginApply(); err != nil {
		return err
	}
	if err = os.Chmod(tmp, 0644); err != nil {
		return err
	}
	if err = os.Rename(tmp, patcher); err != nil {
		return err
	}
	_ = fixOwnership(patcher)
	InstalledHash = LatestHash
	return nil
}
