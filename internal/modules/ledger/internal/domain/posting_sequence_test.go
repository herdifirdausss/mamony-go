package domain

import (
	"errors"
	"math"
	"slices"
	"testing"
)

func TestPostingSequenceBoundary(t *testing.T) {
	t.Parallel()

	currency := fixtureCurrency(t, "USD", 2)
	journal, err := NewJournalDraft("book", currency, []Entry{
		fixtureEntry(t, currency, "cash", Debit, 1),
		fixtureEntry(t, currency, "equity", Credit, 1),
	})
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name      string
		sequence  int64
		wantErr   error
		wantSteps []AccountStep
	}{
		{
			name:     "last representable sequence",
			sequence: math.MaxInt64 - 1,
			wantSteps: []AccountStep{
				{Account: "cash", Delta: 1, After: 1, Sequence: 1},
				{Account: "equity", Delta: 1, After: 1, Sequence: math.MaxInt64},
			},
		},
		{
			name:     "exhausted sequence returns no partial plan",
			sequence: math.MaxInt64,
			wantErr:  ErrRange,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			accounts := []AccountSnapshot{
				fixtureAccount(currency, "cash", CollectionCash, 0),
				fixtureAccount(currency, "equity", ContributedCapital, 0),
			}
			// The second account is evaluated after the first valid step.
			accounts[1].Sequence = tc.sequence
			before := slices.Clone(accounts)
			plan, err := PlanPosting(journal, accounts)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("PlanPosting error = %v, want %v", err, tc.wantErr)
			}
			if steps := plan.Steps(); !slices.Equal(steps, tc.wantSteps) {
				t.Fatalf("steps = %+v, want %+v", steps, tc.wantSteps)
			}
			if tc.wantErr != nil && len(plan.Entries()) != 0 {
				t.Fatal("rejected plan exposes journal entries")
			}
			if !slices.Equal(accounts, before) {
				t.Fatal("PlanPosting modified the input snapshots")
			}
		})
	}
}
