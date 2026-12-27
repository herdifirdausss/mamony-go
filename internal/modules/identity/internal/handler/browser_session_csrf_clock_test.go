package handler

import (
	"bytes"
	"encoding/base64"
	"testing"
	"time"
)

func TestSessionCSRFClockSkewBoundaries(t *testing.T) {
	t.Parallel()
	session := base64.RawURLEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	csrf, err := newSessionCSRF(bytes.Repeat([]byte{0xc1}, 32), "https://mamony.test")
	if err != nil {
		t.Fatal(err)
	}
	issued := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	csrf.clock = func() time.Time { return issued }
	token := csrf.issue(session)
	if token == "" {
		t.Fatal("failed to issue synthetic CSRF token")
	}

	for _, tc := range []struct {
		name    string
		elapsed time.Duration
		valid   bool
	}{
		{"five seconds backward", -5 * time.Second, false},
		{"five seconds forward", 5 * time.Second, true},
		{"last valid second", 15*time.Minute - time.Second, true},
		{"exact expiry", 15 * time.Minute, false},
		{"after expiry", 15*time.Minute + time.Second, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			csrf.clock = func() time.Time { return issued.Add(tc.elapsed) }
			if got := csrf.verify(session, token); got != tc.valid {
				t.Fatalf("verify at offset %s = %t, want %t", tc.elapsed, got, tc.valid)
			}
		})
	}
}
