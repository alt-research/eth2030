package types

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/rlp"
)

func reserved8141Extensions() FrameExtensions {
	return FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision, ReservedNonceKeys8141: true}
}

func TestReservedNonceKeys8141MatchesAllUnchangedD44UpstreamVectors(t *testing.T) {
	fixture, err := os.ReadFile("testdata/eip8141-d44d2fd4.json")
	if err != nil {
		t.Fatal(err)
	}
	// Byte identity is independent of our parser/hash implementation. Historical
	// snapshots remain separate and are still exercised by their original tests.
	object := append([]byte(fmt.Sprintf("blob %d\x00", len(fixture))), fixture...)
	if fmt.Sprintf("%x", sha1.Sum(object)) != "ff77b0d09dab425c061c23b1e57181522bbde235" {
		t.Fatal("upstream d44d2fd4 fixture bytes changed")
	}
	var vectors []struct{ Name, RawTransaction, SigHash, TxHash string }
	if err := json.Unmarshal(fixture, &vectors); err != nil || len(vectors) != 5 {
		t.Fatal("missing upstream cases", err)
	}
	for _, vector := range vectors {
		t.Run(vector.Name, func(t *testing.T) {
			wire, err := hex.DecodeString(strings.TrimPrefix(vector.RawTransaction, "0x"))
			if err != nil {
				t.Fatal(err)
			}
			tx, err := DecodeTxRLP(wire)
			if err != nil {
				t.Fatal(err)
			}
			if err := tx.BindProofClaimsAtRevision(LatestProofClaimsRevision); err != nil {
				t.Fatal(err)
			}
			frame := tx.Inner().(*FrameTx8141)
			if err := frame.ValidateWithExtensions(reserved8141Extensions()); err != nil {
				t.Fatal("reserved-empty layout wrongly requires EIP8250", err)
			}
			if tx.Hash() != HexToHash(vector.TxHash) || tx.SigningHash() != HexToHash(vector.SigHash) {
				t.Fatal("unchanged upstream commitments differ", tx.Hash(), tx.SigningHash())
			}
			encoded, err := tx.EncodeRLP()
			if err != nil || !bytes.Equal(encoded, wire) {
				t.Fatal("canonical trie bytes changed", err)
			}
			before := reserved8141Extensions()
			before.ReservedNonceKeys8141 = false
			if frame.ValidateWithExtensions(before) == nil {
				t.Fatal("reserved layout activated without explicit chain authority")
			}
			keyed := reserved8141Extensions()
			keyed.ReservedNonceKeys8141, keyed.KeyedNonces = false, true
			if err := frame.ValidateWithExtensions(keyed); err != nil || tx.Hash() != HexToHash(vector.TxHash) {
				t.Fatal("EIP8250 changed the already-reserved empty layout", err)
			}
		})
	}
}

func TestReservedNonceKeys8141RejectsNonemptyKeysAndPreservesHistoricalLayout(t *testing.T) {
	base := &FrameProof12714{ChainID: big.NewInt(1), Nonce: 7, Frames: []Frame8141{{Mode: ModeVerify, Flags: 3, Limits: FrameGasLimits{Execution: 1000}}}}
	base, err := base.WithProofClaimsRevision(LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	legacyWire, err := base.Encode()
	if err != nil {
		t.Fatal(err)
	}
	selected, err := base.WithReservedNonceKeys8141()
	if err != nil {
		t.Fatal(err)
	}
	reservedWire, err := selected.Encode()
	if err != nil || bytes.Equal(legacyWire, reservedWire) || base.nonce8250 {
		t.Fatal("selection rewrote historical data or omitted the reserved field", err)
	}
	fields := []rlp.RawValue{}
	if err := rlp.DecodeBytes(reservedWire[1:], &fields); err != nil || len(fields) != 7 || !bytes.Equal(fields[1], []byte{0xc0}) {
		t.Fatal("reserved nonce_keys is not the canonical empty list", err)
	}
	legacy, _ := DecodeTxRLP(legacyWire)
	current, _ := DecodeTxRLP(reservedWire)
	before := reserved8141Extensions()
	before.ReservedNonceKeys8141 = false
	if legacy.Inner().(*FrameTx8141).ValidateWithExtensions(before) != nil || current.Inner().(*FrameTx8141).ValidateWithExtensions(before) == nil || legacy.Inner().(*FrameTx8141).ValidateWithExtensions(reserved8141Extensions()) == nil {
		t.Fatal("old/new activation boundaries changed")
	}
	if err := current.Inner().(*FrameTx8141).ValidateWithExtensions(reserved8141Extensions()); err != nil {
		t.Fatal(err)
	}
	selected.nonceKeys8250 = []*big.Int{big.NewInt(0)}
	nonempty := NewFrameTransaction12714(selected).Inner().(*FrameTx8141)
	if nonempty.ValidateWithExtensions(reserved8141Extensions()) == nil {
		t.Fatal("reserved field enabled keyed nonce semantics")
	}
	keyed := reserved8141Extensions()
	keyed.KeyedNonces = true
	if err := nonempty.ValidateWithExtensions(keyed); err != nil {
		t.Fatal("explicit existing keyed composition lost", err)
	}
	if _, err := selected.WithReservedNonceKeys8141(); err == nil {
		t.Fatal("constructor silently discarded a nonempty key set")
	}
	selected.nonceKeys8250 = nil
	selected.Nonce = math.MaxUint64
	if NewFrameTransaction12714(selected).Inner().(*FrameTx8141).ValidateWithExtensions(reserved8141Extensions()) == nil {
		t.Fatal("reserved account nonce wrapped")
	}
}

func TestReservedNonceKeys8141RequiresZeroProofFlagsWithoutReinterpretingHistory(t *testing.T) {
	for _, flags := range []uint8{0, ProofCommitFlag12714, ProofReadFlag12714, FrameApprovePayment, FrameAtomicBatch, 255} {
		t.Run(fmt.Sprintf("flags_%02x", flags), func(t *testing.T) {
			// Structural/profile test: this opaque witness grants no crypto
			// authority. The existing native backend tests verify genuine proofs.
			data := bytes.Repeat([]byte{1}, 65)
			base := &FrameProof12714{ChainID: big.NewInt(1), Frames: []Frame8141{
				{Mode: ModeProofClaims75fa, Flags: flags, Limits: FrameGasLimits{Execution: 1000}, Data: data},
				{Mode: ModeVerify, Flags: FrameApproveExecution | FrameApprovePayment, Limits: FrameGasLimits{Execution: 1000}},
			}}
			base, err := base.WithProofClaimsRevision(LatestProofClaimsRevision)
			if err != nil {
				t.Fatal(err)
			}
			reserved, err := base.WithReservedNonceKeys8141()
			if err != nil {
				t.Fatal(err)
			}
			before, err := reserved.Encode()
			if err != nil {
				t.Fatal(err)
			}
			old := FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision}
			for _, keyed := range []bool{false, true} {
				current := reserved8141Extensions()
				current.KeyedNonces = keyed
				frame := NewFrameTransaction12714(reserved).Inner().(*FrameTx8141)
				if got := frame.ValidateWithExtensions(current); (got == nil) != (flags == 0) {
					t.Fatalf("d44 flags=%d keyed=%t validation=%v", flags, keyed, got)
				}
			}
			for _, keyed := range []bool{false, true} {
				ext := old
				ext.KeyedNonces = keyed
				profile := base
				if keyed {
					profile = reserved
				}
				frame := NewFrameTransaction12714(profile).Inner().(*FrameTx8141)
				if got := frame.ValidateWithExtensions(ext); (got == nil) != (flags == 0 || flags == ProofCommitFlag12714) {
					t.Fatalf("historical flags=%d keyed=%t validation=%v", flags, keyed, got)
				}
			}
			after, err := reserved.Encode()
			if err != nil || !bytes.Equal(before, after) || reserved.Frames[0].Flags != flags {
				t.Fatal("validation changed retained witness bytes or flags", err)
			}
		})
	}
}
