// SPDX-License-Identifier: Apache-2.0
package config

import "testing"

func TestConfigValueRedacted(t *testing.T) {
	secret := ConfigValue{Key: "github-token", Value: "ghp_secret", Source: "user"}
	if got := secret.Redacted().Value; got != RedactedValue {
		t.Errorf("github-token value = %v, want %q", got, RedactedValue)
	}
	if secret.Value != "ghp_secret" {
		t.Error("Redacted must not modify the receiver")
	}

	empty := ConfigValue{Key: "github-token", Value: ""}
	if got := empty.Redacted().Value; got != "" {
		t.Errorf("empty github-token value = %v, want empty", got)
	}

	plain := ConfigValue{Key: "log-level", Value: "debug"}
	if got := plain.Redacted().Value; got != "debug" {
		t.Errorf("log-level value = %v, want debug", got)
	}
}
