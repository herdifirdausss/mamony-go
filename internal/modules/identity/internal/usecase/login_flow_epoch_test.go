package usecase

import (
	"context"
	"net/netip"
	"testing"
)

type loginEpochFixture struct {
	candidate AuthenticatedSubject
	calls     int
}

func (f *loginEpochFixture) AuthenticateWithEpoch(context.Context, string, string) (AuthenticatedSubject, error) {
	f.calls++
	return f.candidate, nil
}

func TestPasswordLoginFlowChecksCandidateEpoch(t *testing.T) {
	t.Parallel()

	const subject = "sub_0123456789012345678901"
	const validEpoch = 7
	peer := netip.MustParseAddr("192.0.2.1")
	for _, tc := range []struct {
		name    string
		epoch   int64
		want    AuthenticatedSubject
		wantErr error
	}{
		{"zero_epoch", 0, AuthenticatedSubject{}, ErrPasswordLoginUnavailable},
		{"negative_epoch", -1, AuthenticatedSubject{}, ErrPasswordLoginUnavailable},
		{"positive_epoch", validEpoch, AuthenticatedSubject{SubjectID: subject, SessionEpoch: validEpoch}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			admission := &loginGateFake{allowed: true}
			password := &loginEpochFixture{candidate: AuthenticatedSubject{SubjectID: subject, SessionEpoch: tc.epoch}}
			flow, err := NewPasswordLoginFlow(admission, password)
			if err != nil {
				t.Fatal(err)
			}

			got, err := flow.AuthenticateWithEpoch(t.Context(), "alice@example.test", "synthetic passphrase", peer)
			if err != tc.wantErr || got != tc.want {
				t.Fatalf("candidate=%+v error=%v, want %+v and %v", got, err, tc.want, tc.wantErr)
			}
			if admission.calls != 1 || password.calls != 1 {
				t.Fatalf("admission calls=%d password calls=%d, want one of each", admission.calls, password.calls)
			}
		})
	}
}
