package uninstall

import "testing"

func TestPsQuoteDoublesEveryQuoteKind(t *testing.T) {
	got := psQuote("a'b\u2019c")
	if want := "'a''b\u2019\u2019c'"; got != want {
		t.Errorf("psQuote = %s, want %s", got, want)
	}
}
