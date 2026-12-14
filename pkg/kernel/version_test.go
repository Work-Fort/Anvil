// SPDX-License-Identifier: Apache-2.0
package kernel

import "testing"

func TestResolveVersionWithoutNetwork(t *testing.T) {
	got, err := ResolveVersion("6.18.62")
	if err != nil || got != "6.18.62" {
		t.Errorf("got %q, %v", got, err)
	}
	for _, bad := range []string{"6", "6.19-rc1", "6.18.62/../x", "v6.18"} {
		if _, err := ResolveVersion(bad); err == nil {
			t.Errorf("%q: expected an error", bad)
		}
	}
}

func TestNewestInSeries(t *testing.T) {
	versions := []string{"7.0", "6.18.9", "6.18.67", "6.1.200", "6.19-rc1"}
	for s, want := range map[series]string{"6.18": "6.18.67", "6.1": "6.1.200", "7.0": "7.0"} {
		if got, err := newestInSeries(s, versions); err != nil || got != want {
			t.Errorf("%s: got %q, %v, want %q", s, got, err, want)
		}
	}
	if _, err := newestInSeries("5.4", versions); err == nil {
		t.Error("expected an unlisted series to be rejected")
	}
}
