package core

import (
	"errors"
	"fmt"
	"strings"
)

// Chain identifies the address family targeted by a vanity search.
type Chain string

const (
	ChainBitcoin  Chain = "bitcoin"
	ChainEthereum Chain = "ethereum"
)

// Spec describes a normalized vanity address request.
type Spec struct {
	Chain   Chain
	Prefix  string
	Suffix  string
	Threads int
	Limit   int
}

// ParseChain maps a user supplied chain name onto a supported Chain value.
func ParseChain(raw string) (Chain, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "btc", "bitcoin":
		return ChainBitcoin, nil
	case "eth", "ethereum":
		return ChainEthereum, nil
	default:
		return "", fmt.Errorf("unsupported chain %q: expected bitcoin or ethereum", raw)
	}
}

// ParseSpec validates and normalizes a prefix/suffix request for a chain.
// Ethereum patterns are lowercased and may carry an optional 0x prefix;
// Bitcoin patterns are kept verbatim because Base58 is case sensitive.
func ParseSpec(chain Chain, prefix, suffix string, threads, limit int) (Spec, error) {
	if chain != ChainBitcoin && chain != ChainEthereum {
		return Spec{}, fmt.Errorf("unsupported chain %q", chain)
	}
	prefix = strings.TrimSpace(prefix)
	suffix = strings.TrimSpace(suffix)
	if chain == ChainEthereum {
		prefix = strings.ToLower(prefix)
		suffix = strings.ToLower(suffix)
		prefix = strings.TrimPrefix(prefix, "0x")
		suffix = strings.TrimSuffix(suffix, "0x")
	}
	if prefix == "" && suffix == "" {
		return Spec{}, errors.New("a prefix or a suffix is required")
	}
	if err := validatePattern(chain, prefix); err != nil {
		return Spec{}, fmt.Errorf("invalid prefix: %w", err)
	}
	if err := validatePattern(chain, suffix); err != nil {
		return Spec{}, fmt.Errorf("invalid suffix: %w", err)
	}
	if threads <= 0 {
		threads = 1
	}
	if limit <= 0 {
		limit = 1
	}
	return Spec{Chain: chain, Prefix: prefix, Suffix: suffix, Threads: threads, Limit: limit}, nil
}

func validatePattern(chain Chain, pattern string) error {
	if pattern == "" {
		return nil
	}
	if chain == ChainEthereum {
		if len(pattern) > 40 {
			return errors.New("pattern longer than a 40 character hex address")
		}
		for _, r := range pattern {
			if !strings.ContainsRune("0123456789abcdef", r) {
				return fmt.Errorf("character %q is not valid hex", r)
			}
		}
		return nil
	}
	const base58 = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	if len(pattern) > 34 {
		return errors.New("pattern longer than a 34 character Base58 address")
	}
	for _, r := range pattern {
		if !strings.ContainsRune(base58, r) {
			return fmt.Errorf("character %q is not valid Base58", r)
		}
	}
	return nil
}
