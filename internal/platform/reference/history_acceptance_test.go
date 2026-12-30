package reference

import (
	"errors"
	"slices"
	"testing"
)

func TestHistoryExtensionRecordedAtAcceptanceBoundary(t *testing.T) {
	t.Parallel()

	const cutoff = "2030-01-10T00:00:00Z"
	definitions, events := historyFixture()
	previous := mustHistory(t, "fixture-release:1", cutoff, definitions[:1], events[:1])

	for _, tc := range []struct {
		name     string
		recorded string
		wantErr  error
	}{
		{"at previous acceptance", cutoff, errHistoryConflict},
		{"just after previous acceptance", "2030-01-10T00:00:01Z", nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// A later effective day keeps the effective-date guard separate
			// from the recorded-time cutoff under test.
			nextEvents := append(slices.Clone(events[:1]), historyEvent{
				definition: definitions[0].id,
				effective:  "2030-01-11",
				recorded:   tc.recorded,
				evidence:   "fixture-evidence:99",
				activate:   false,
			})
			next := mustHistory(t, "fixture-release:2", "2030-01-12T00:00:00Z", definitions[:1], nextEvents)
			if err := requireHistoryExtension(previous, next); !errors.Is(err, tc.wantErr) {
				t.Fatalf("recorded=%s, extension error=%v, want %v", tc.recorded, err, tc.wantErr)
			}
		})
	}
}
