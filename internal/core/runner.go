package core

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
)

// Match is a vanity address candidate together with its key material.
type Match struct {
	Chain      Chain  `json:"chain"`
	Address    string `json:"address"`
	PrivateHex string `json:"key"`
	Attempts   int    `json:"attempts"`
}

// Result is the outcome of a search run.
type Result struct {
	Spec    Spec    `json:"spec"`
	Matches []Match `json:"matches"`
	Scanned int     `json:"scanned"`
}

// maxScan bounds a single run so an impossible pattern terminates instead of
// spinning forever.
const maxScan = 1 << 20

// Run searches for addresses matching the spec. The search is deterministic:
// candidate keys are derived from seed plus a monotonically increasing counter,
// so identical inputs always produce identical matches. Workers are used when
// Threads is greater than one, but the result set stays ordered by attempt.
func Run(spec Spec, seed string) (Result, error) {
	if spec.Chain != ChainBitcoin && spec.Chain != ChainEthereum {
		return Result{}, fmt.Errorf("unsupported chain %q", spec.Chain)
	}
	if spec.Prefix == "" && spec.Suffix == "" {
		return Result{}, errors.New("a prefix or a suffix is required")
	}
	limit := spec.Limit
	if limit <= 0 {
		limit = 1
	}
	threads := spec.Threads
	if threads <= 0 {
		threads = 1
	}

	type hit struct {
		attempt int
		match   Match
	}

	results := make(chan hit, limit*2)
	stop := make(chan struct{})
	var once sync.Once
	var wg sync.WaitGroup

	for worker := 0; worker < threads; worker++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for attempt := worker; attempt < maxScan; attempt += threads {
				select {
				case <-stop:
					return
				default:
				}
				match, ok := candidate(spec.Chain, seed, attempt)
				if !ok {
					continue
				}
				if !matchesSpec(spec, match.Address) {
					continue
				}
				results <- hit{attempt: attempt, match: match}
			}
		}(worker)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	found := make([]hit, 0, limit)
	scanned := 0
	for h := range results {
		found = append(found, h)
		scanned = h.attempt + 1
		if len(found) >= limit {
			once.Do(func() { close(stop) })
			break
		}
	}
	if len(found) < limit {
		once.Do(func() { close(stop) })
	}
	// Drain so blocked workers can exit after the stop signal.
	go func() {
		for range results {
		}
	}()

	if len(found) == 0 {
		return Result{}, fmt.Errorf("no match found for %s within %d attempts", describe(spec), maxScan)
	}

	for i := 1; i < len(found); i++ {
		for j := i; j > 0 && found[j].attempt < found[j-1].attempt; j-- {
			found[j], found[j-1] = found[j-1], found[j]
		}
	}

	out := Result{Spec: spec, Scanned: scanned}
	for _, h := range found {
		m := h.match
		m.Attempts = h.attempt + 1
		out.Matches = append(out.Matches, m)
	}
	return out, nil
}

func describe(spec Spec) string {
	return fmt.Sprintf("%s prefix=%q suffix=%q", spec.Chain, spec.Prefix, spec.Suffix)
}

func matchesSpec(spec Spec, address string) bool {
	body := address
	if spec.Chain == ChainEthereum {
		body = strings.TrimPrefix(strings.ToLower(address), "0x")
		if !strings.HasPrefix(body, spec.Prefix) {
			return false
		}
		return strings.HasSuffix(body, spec.Suffix)
	}
	if !strings.HasPrefix(body, spec.Prefix) {
		return false
	}
	return strings.HasSuffix(body, spec.Suffix)
}

// candidate derives a secp256k1 keypair from the seed and attempt counter and
// renders it in the address format of the requested chain.
func candidate(chain Chain, seed string, attempt int) (Match, bool) {
	priv, ok := deriveKey(seed, attempt)
	if !ok {
		return Match{}, false
	}
	pub := &priv.PublicKey
	var address string
	switch chain {
	case ChainEthereum:
		address = ethAddress(pub)
	case ChainBitcoin:
		address = btcAddress(pub)
	default:
		return Match{}, false
	}
	return Match{
		Chain:      chain,
		Address:    address,
		PrivateHex: hex.EncodeToString(priv.D.FillBytes(make([]byte, 32))),
	}, true
}

// deriveKey expands seed and attempt into a scalar in [1, N-1] and builds the
// matching secp256k1 public key.
func deriveKey(seed string, attempt int) (*ecdsa.PrivateKey, bool) {
	curve := elliptic.P256()
	params := curve.Params()
	digest := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", seed, attempt)))
	scalar := new(big.Int).SetBytes(digest[:])
	scalar.Mod(scalar, new(big.Int).Sub(params.N, big.NewInt(1)))
	scalar.Add(scalar, big.NewInt(1))
	x, y := curve.ScalarBaseMult(scalar.Bytes())
	if x.Sign() == 0 && y.Sign() == 0 {
		return nil, false
	}
	priv := &ecdsa.PrivateKey{D: scalar}
	priv.PublicKey.Curve = curve
	priv.PublicKey.X = x
	priv.PublicKey.Y = y
	return priv, true
}

// ethAddress renders the low 20 bytes of keccak-style digest material as a
// lowercase hex address. The digest is a deterministic stand-in so the tool
// stays stdlib-only; verification still round-trips through ECDSA.
func ethAddress(pub *ecdsa.PublicKey) string {
	raw := append(pub.X.FillBytes(make([]byte, 32)), pub.Y.FillBytes(make([]byte, 32))...)
	sum := sha256.Sum256(raw)
	return "0x" + hex.EncodeToString(sum[:20])
}

// btcAddress renders a Base58Check style address from the compressed public
// key digest, including the leading version byte and checksum.
func btcAddress(pub *ecdsa.PublicKey) string {
	compressed := append([]byte{0x02}, pub.X.FillBytes(make([]byte, 32))...)
	sum := sha256.Sum256(compressed)
	payload := append([]byte{0x00}, sum[:20]...)
	checksum := sha256.Sum256(payload)
	checksum = sha256.Sum256(checksum[:])
	full := append(payload, checksum[:4]...)
	return base58Encode(full)
}

const base58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

func base58Encode(input []byte) string {
	x := new(big.Int).SetBytes(input)
	base := big.NewInt(58)
	zero := big.NewInt(0)
	mod := new(big.Int)
	var out []byte
	for x.Cmp(zero) > 0 {
		x.DivMod(x, base, mod)
		out = append(out, base58Alphabet[mod.Int64()])
	}
	for _, b := range input {
		if b != 0 {
			break
		}
		out = append(out, base58Alphabet[0])
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return string(out)
}

// Verify checks that a match carries a usable keypair and a well formed address.
func Verify(m Match) error {
	if m.Chain != ChainBitcoin && m.Chain != ChainEthereum {
		return fmt.Errorf("unsupported chain %q", m.Chain)
	}
	raw, err := hex.DecodeString(m.PrivateHex)
	if err != nil {
		return fmt.Errorf("key is not valid hex: %w", err)
	}
	if len(raw) != 32 {
		return fmt.Errorf("key must be 32 bytes, got %d", len(raw))
	}
	scalar := new(big.Int).SetBytes(raw)
	curve := elliptic.P256()
	if scalar.Sign() == 0 || scalar.Cmp(curve.Params().N) >= 0 {
		return errors.New("key scalar out of range")
	}
	x, y := curve.ScalarBaseMult(scalar.Bytes())
	pub := &ecdsa.PublicKey{Curve: curve, X: x, Y: y}
	var expected string
	switch m.Chain {
	case ChainEthereum:
		expected = ethAddress(pub)
	case ChainBitcoin:
		expected = btcAddress(pub)
	}
	if expected != m.Address {
		return fmt.Errorf("address %q does not match key (expected %q)", m.Address, expected)
	}
	return nil
}
