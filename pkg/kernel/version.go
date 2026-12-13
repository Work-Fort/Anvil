// SPDX-License-Identifier: Apache-2.0
package kernel

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
)

const releasesURL = "https://www.kernel.org/releases.json"

var (
	seriesPattern = regexp.MustCompile(`^\d+\.\d+$`)
	pointPattern  = regexp.MustCompile(`^\d+\.\d+\.\d+$`)
)

// ResolveVersion turns a requested version into the release to build. An
// X.Y.Z release is used as given, so that older point releases stay buildable.
// A series such as 6.18 resolves to its newest release, and "" or "latest" to
// the latest stable release.
func ResolveVersion(version string) (string, error) {
	switch {
	case version == "" || version == "latest":
		return GetLatestKernelVersion()
	case pointPattern.MatchString(version):
		return version, nil
	case !seriesPattern.MatchString(version):
		return "", fmt.Errorf("invalid kernel version %q (use X.Y.Z, a series X.Y, or latest)", version)
	}

	client := &http.Client{Timeout: httpTimeout}
	resp, err := client.Get(releasesURL)
	if err != nil {
		return "", fmt.Errorf("failed to fetch kernel.org releases: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("kernel.org releases returned status: %s", resp.Status)
	}

	var data struct {
		Releases []struct {
			Version string `json:"version"`
		} `json:"releases"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return "", fmt.Errorf("failed to parse kernel.org releases: %w", err)
	}
	versions := make([]string, len(data.Releases))
	for i, release := range data.Releases {
		versions[i] = release.Version
	}
	return newestInSeries(series(version), versions)
}

type series string

func newestInSeries(s series, versions []string) (string, error) {
	best, bestPoint := "", -1
	for _, version := range versions {
		point := 0
		if version != string(s) {
			rest, ok := strings.CutPrefix(version, string(s)+".")
			if !ok {
				continue
			}
			n, err := strconv.Atoi(rest)
			if err != nil {
				continue
			}
			point = n
		}
		if point > bestPoint {
			best, bestPoint = version, point
		}
	}
	if best == "" {
		return "", fmt.Errorf("series %s is not listed by kernel.org, give a full X.Y.Z version", s)
	}
	return best, nil
}
