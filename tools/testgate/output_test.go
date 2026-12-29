package main

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestSummarizeEventsPreservesOutput(t *testing.T) {
	t.Parallel()

	const storage = "TestPostgresLedgerK2aStorage"
	const restore = "TestPostgresLedgerK2aRestore"
	events := []testEvent{
		{Action: "output", Package: requiredPackage, Test: storage, Output: "--- PASS: " + storage + " (0.01s)\n"},
		{Action: "pass", Package: requiredPackage, Test: storage},
		{Action: "output", Package: requiredPackage, Test: restore, Output: "\n    restore fixture check failed\n"},
		{Action: "output", Package: requiredPackage, Test: restore, Output: "--- FAIL: " + restore + " (0.02s)\n"},
		{Action: "fail", Package: requiredPackage, Test: restore},
	}
	var input bytes.Buffer
	encoder := json.NewEncoder(&input)
	for _, event := range events {
		if err := encoder.Encode(event); err != nil {
			t.Fatal(err)
		}
	}

	var output bytes.Buffer
	passed, err := summarizeEvents(&input, &output)
	if err != nil {
		t.Fatal(err)
	}
	const wantOutput = "--- PASS: TestPostgresLedgerK2aStorage (0.01s)\n" +
		"\n    restore fixture check failed\n" +
		"--- FAIL: TestPostgresLedgerK2aRestore (0.02s)\n"
	if got := output.String(); got != wantOutput {
		t.Fatalf("output = %q, want %q", got, wantOutput)
	}
	if len(passed) != 1 || !passed[storage] {
		t.Fatalf("passed = %v, want only %s", passed, storage)
	}
}
