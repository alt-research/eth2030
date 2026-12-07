package types

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/ethereum/go-ethereum/rlp"
)

func bogota3Extensions() FrameExtensions {
	return FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: LatestProofClaimsRevision, KeyedNonces: true, Assert7906: true}
}

func TestBogota3NoProofAssertionUsesChainAuthority(t *testing.T) {
	p := &FrameProof12714{ChainID: big.NewInt(1), Frames: []Frame8141{{Mode: 1, Flags: 3}, {Mode: ModeAssertClaims7906}}}
	p, err := p.WithProofClaimsRevision(LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := p.Encode()
	if err != nil {
		t.Fatal(err)
	}
	tx, err := DecodeTxRLP(wire)
	if err != nil {
		t.Fatal(err)
	}
	unbound := tx.Hash()
	if err := tx.BindProofClaimsAtRevision(LatestProofClaimsRevision); err != nil {
		t.Fatal(err)
	}
	f := tx.Inner().(*FrameTx8141)
	ext := bogota3Extensions()
	ext.KeyedNonces = false
	if err := f.ValidateWithExtensions(ext); err != nil {
		t.Fatal(err)
	}
	if !f.IsAssertionFrame7906(1) || f.ProofCount12714() != 0 {
		t.Fatal("mode-4 assertion confused with historical proof")
	}
	want, _ := p.IdentifyingHash()
	if tx.Hash() != want || tx.Hash() == unbound {
		t.Fatal("authority did not bind identity")
	}
	encoded, _ := tx.EncodeRLP()
	if !bytes.Equal(encoded, wire) {
		t.Fatal("authority changed wire")
	}
	if err := tx.BindProofClaimsAtRevision(ProofClaimsRevision); err == nil {
		t.Fatal("shared transaction rebound")
	}
	copyTx := NewTransaction(f)
	if copyTx.Hash() == tx.Hash() {
		t.Fatal("copy implicitly retained bound hash policy")
	}
	if err := copyTx.BindProofClaimsAtRevision(LatestProofClaimsRevision); err != nil || copyTx.Hash() != want {
		t.Fatal("copy lost mode authority", err)
	}
}

func TestBogota3KeyedActivationRequiresReplacementEnvelope(t *testing.T) {
	// EIP-8250 replaces nonce with consecutive nonce_keys/nonce_seq fields;
	// the six-field PROOF payload is valid only before that activation.
	p := &FrameProof12714{ChainID: big.NewInt(1), Frames: []Frame8141{{Mode: 1, Flags: 3}, {Mode: ModeAssertClaims7906}}}
	p, err := p.WithProofClaimsRevision(LatestProofClaimsRevision)
	if err != nil {
		t.Fatal(err)
	}
	wire, err := p.Encode()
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
	f := tx.Inner().(*FrameTx8141)
	ext := bogota3Extensions()
	ext.KeyedNonces = false
	if err := f.ValidateWithExtensions(ext); err != nil {
		t.Fatal("standalone PROOF no longer valid", err)
	}
	ext.KeyedNonces = true
	if err := f.ValidateWithExtensions(ext); err == nil {
		t.Fatal("six-field payload accepted after nonce replacement activation")
	}
}

func TestBogota3OfficialKeyedProofHashVectors(t *testing.T) {
	raw, err := os.ReadFile("../../../specs/hegota/experiments/bogota-devnet3/keyed-transaction-hash-vectors.json")
	if err != nil {
		t.Fatal(err)
	}
	var vectors []struct{ Name, RawTransaction, SigHash, TxHash string }
	if err := json.Unmarshal(raw, &vectors); err != nil {
		t.Fatal(err)
	}
	if len(vectors) != 7 {
		t.Fatal("missing upstream vectors")
	}
	for _, v := range vectors {
		t.Run(v.Name, func(t *testing.T) {
			wire, err := hex.DecodeString(strings.TrimPrefix(v.RawTransaction, "0x"))
			if err != nil {
				t.Fatal(err)
			}
			tx, err := DecodeTxRLP(wire)
			if err != nil {
				t.Fatal(err)
			}
			f := tx.Inner().(*FrameTx8141)
			if f.NonceProfile8250() == nil || f.ProofProfile12714() == nil {
				t.Fatal("combined schema lost")
			}
			if err := f.ValidateWithExtensions(bogota3Extensions()); err != nil {
				t.Fatal(err)
			}
			tx.BindProofClaims()
			if tx.Hash() != HexToHash(v.TxHash) || tx.SigningHash() != HexToHash(v.SigHash) {
				t.Fatal("official hashes differ", tx.Hash(), tx.SigningHash())
			}
			encoded, err := tx.EncodeRLP()
			if err != nil || !bytes.Equal(encoded, wire) {
				t.Fatal("changed trie bytes", err)
			}
			p, err := DecodeProofClaimsAtRevision(wire, LatestProofClaimsRevision)
			if err != nil {
				t.Fatal(err)
			}
			h, err := p.IdentifyingHash()
			if err != nil || h != tx.Hash() {
				t.Fatal("standalone identity differs", err)
			}
			if err := f.ValidateWithExtensions(FrameExtensions{Proof12714: true, ProofClaims: true, ProofClaimsRevision: ProofClaimsRevision, KeyedNonces: true}); err == nil {
				t.Fatal("historical revision accepted latest composition")
			}
		})
	}
}

func TestBogota3KeyedProofRejectsMalformedWire(t *testing.T) {
	p := &FrameTx8250Delta{ChainID: big.NewInt(1), NonceKeys: []*big.Int{big.NewInt(1)}, Frames: []Frame8141{{Mode: ModeVerify, Flags: 3, Limits: FrameGasLimits{Execution: 1000}}}}
	tx := NewFrameTransactionProof8250(p)
	wire, err := tx.EncodeRLP()
	if err != nil {
		t.Fatal(err)
	}
	var fields []rlp.RawValue
	if err := rlp.DecodeBytes(wire[1:], &fields); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"duplicate", "descending", "oversized-key", "too-many-keys", "noncanonical-key", "too-many-frames", "too-many-blobs", "empty-max-sequence"} {
		t.Run(name, func(t *testing.T) {
			bad := append([]rlp.RawValue(nil), fields...)
			switch name {
			case "duplicate":
				bad[1], _ = rlp.EncodeToBytes([]uint64{1, 1})
			case "descending":
				bad[1], _ = rlp.EncodeToBytes([]uint64{2, 1})
			case "oversized-key":
				bad[1], _ = rlp.EncodeToBytes([]*big.Int{new(big.Int).Lsh(big.NewInt(1), 256)})
			case "too-many-keys":
				bad[1], _ = rlp.EncodeToBytes(make([]uint64, 17))
			case "noncanonical-key":
				bad[1] = []byte{0xc2, 0x81, 0x01}
			case "too-many-frames":
				bad[4], _ = rlp.EncodeToBytes(make([]Frame8141, 65))
			case "too-many-blobs":
				bad[6], _ = rlp.EncodeToBytes(make([]Hash, 7))
			case "empty-max-sequence":
				bad[1] = []byte{0xc0}
				bad[2], _ = rlp.EncodeToBytes(^uint64(0))
			}
			payload, _ := rlp.EncodeToBytes(bad)
			if _, err := DecodeTxRLP(append([]byte{FrameTxType}, payload...)); err == nil {
				t.Fatal("malformed keyed proof accepted")
			}
		})
	}
}

func TestBogota3AssertionSuffixAndRecentRootGrammar(t *testing.T) {
	v := ProofClaimsVerifierAddresses()[0]
	proof := Frame8141{Mode: 3, Target: &v, Data: append([]byte{1}, make([]byte, 63)...), Limits: FrameGasLimits{Execution: 3100}}
	root := Frame8141{Mode: ModeVerify, Target: &RecentRootAddress, Data: (RecentRootReference{Slot: 1}).AppendTo(nil), Limits: FrameGasLimits{Execution: 10000}}
	verify := Frame8141{Mode: ModeVerify, Flags: 3, Limits: FrameGasLimits{Execution: 1000}}
	assertion := Frame8141{Mode: ModeAssertClaims7906, Limits: FrameGasLimits{Execution: 10000}}
	for _, name := range []string{"valid", "no-proofs", "wrong-assert-mode", "non-suffix", "batch-before-assert", "duplicate-root", "root-after-verify", "proof-after-root"} {
		t.Run(name, func(t *testing.T) {
			frames := []Frame8141{proof, root, verify, assertion}
			switch name {
			case "no-proofs":
				frames = frames[1:]
			case "wrong-assert-mode":
				frames[3].Mode = 3
			case "non-suffix":
				frames = append(frames, Frame8141{Mode: ModeSender})
			case "batch-before-assert":
				frames = append(frames[:3], Frame8141{Mode: ModeSender, Flags: FrameAtomicBatch}, assertion)
			case "duplicate-root":
				frames = []Frame8141{proof, root, root, verify, assertion}
			case "root-after-verify":
				frames = []Frame8141{proof, verify, root, assertion}
			case "proof-after-root":
				frames = []Frame8141{root, proof, verify, assertion}
			}
			tx := NewFrameTransactionProof8250(&FrameTx8250Delta{ChainID: big.NewInt(1), Frames: frames})
			f := tx.Inner().(*FrameTx8141)
			_, err := f.ValidationPrefix8141WithExtensions(2, bogota3Extensions())
			if (err == nil) != (name == "valid" || name == "no-proofs") {
				t.Fatal("unexpected grammar", err)
			}
			if err == nil && !f.IsAssertionFrame7906(len(frames)-1) {
				t.Fatal("ASSERT not recognized")
			}
		})
	}
}
