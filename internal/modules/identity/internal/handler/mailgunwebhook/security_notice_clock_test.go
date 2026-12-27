package mailgunwebhook

import (
	"net/http"
	"testing"
	"time"
)

func TestSecurityNoticeWebhookClockSkewBoundaries(t *testing.T) {
	t.Parallel()
	key := []byte("synthetic-webhook-key-32-bytes!!")
	now := time.Date(2026, 12, 8, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name   string
		offset time.Duration
		status int
		calls  int
	}{
		{"one minute too old", -9*time.Hour - time.Minute, http.StatusNotAcceptable, 0},
		{"one second too old", -9*time.Hour - time.Second, http.StatusNotAcceptable, 0},
		{"oldest accepted", -9 * time.Hour, http.StatusOK, 1},
		{"five seconds ahead", 5 * time.Second, http.StatusOK, 1},
		{"latest accepted", 15 * time.Minute, http.StatusOK, 1},
		{"one second too far ahead", 15*time.Minute + time.Second, http.StatusNotAcceptable, 0},
		{"one minute too far ahead", 16 * time.Minute, http.StatusNotAcceptable, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			recorder := &fakeNoticeWebhookRecorder{}
			h, err := NewSecurityNotice([][]byte{key}, "mg.example.test", recorder)
			if err != nil {
				t.Fatal(err)
			}
			h.clock = func() time.Time { return now }
			body := syntheticMailgunSignedPayload(t, key, now.Add(tc.offset), "delivered", "",
				"mg.example.test", "<m1@mg.example.test>", "evt-clock")
			status := runSyntheticNoticeWebhook(t, h, body)
			if status != tc.status || recorder.calls != tc.calls {
				t.Fatalf("status %d, recorder calls %d, want %d and %d", status, recorder.calls, tc.status, tc.calls)
			}
		})
	}
}
