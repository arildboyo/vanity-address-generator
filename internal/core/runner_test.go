package core

import (
	"strings"
	"testing"
)

func TestParseSpecValidation(t *testing.T) {
	spec, err := ParseSpec(ChainEthereum, "0xAB", "", 0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if spec.Prefix != "ab" {
		t.Fatalf("expected normalized prefix ab, got %q", spec.Prefix)
	}
	if spec.Threads != 1 || spec.Limit != 1 {
		t.Fatalf("expected defaults threads=1 limit=1, got %d/%d", spec.Threads, spec.Limit)
	}
	if _, err := ParseSpec(ChainEthereum, "", "", 1, 1); err == nil {
		t.Fatal("expected error when prefix and suffix are empty")
	}
	if _, err := ParseSpec(ChainBitcoin, "0", "", 1, 1); err == nil {
		t.Fatal("expected error for a non Base58 character")
	}
}

func TestRunnerFindsDeterministicMatch(t *testing.T) {
	spec, err := ParseSpec(ChainEthereum, "a", "", 2, 1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	first, err := Run(spec, "unit-test-seed")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(first.Matches) != 1 {
		t.Fatalf("expected 1 match, got %d", len(first.Matches))
	}
	match := first.Matches[0]
	if !strings.HasPrefix(match.Address, "0xa") {
		t.Fatalf("address %q does not start with 0xa", match.Address)
	}
	if err := Verify(match); err != nil {
		t.Fatalf("verify failed: %v", err)
	}
	second, err := Run(spec, "unit-test-seed")
	if err != nil {
		t.Fatalf("unexpected error on rerun: %v", err)
	}
	if second.Matches[0].Address != match.Address || second.Matches[0].PrivateHex != match.PrivateHex {
		t.Fatalf("run was not deterministic: %+v vs %+v", match, second.Matches[0])
	}
}
