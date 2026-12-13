// SPDX-License-Identifier: Apache-2.0
package signing

import "time"

// keyJSON is the JSON form of a signing key. A zero expiry means never.
func keyJSON(id, fingerprint, name, email string, created, expires time.Time) map[string]any {
	key := map[string]any{
		"key_id":      id,
		"fingerprint": fingerprint,
		"name":        name,
		"email":       email,
		"created":     created.Format(time.RFC3339),
		"expires":     nil,
	}
	if !expires.IsZero() {
		key["expires"] = expires.Format(time.RFC3339)
	}
	return key
}
