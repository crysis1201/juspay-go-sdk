package juspay

import "testing"

func TestTransactionResponseStatusID(t *testing.T) {
	tests := []struct {
		status string
		want   int
		ok     bool
	}{
		{"AUTHORIZED", StatusIDAuthorized, true},
		{"CHARGED", StatusIDCharged, true},
		{"AUTHORIZING", StatusIDAuthorizing, true},
		{"SOMETHING_NEW", 0, false},
		{"", 0, false},
	}
	for _, tt := range tests {
		got, ok := (&TransactionResponse{Status: tt.status}).StatusID()
		if got != tt.want || ok != tt.ok {
			t.Errorf("StatusID(%q) = %d, %v; want %d, %v", tt.status, got, ok, tt.want, tt.ok)
		}
	}
}
