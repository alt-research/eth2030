package eth

import (
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/internal/testutil/proof8504"
	"github.com/eth2030/eth2030/p2p"
	gethrlp "github.com/ethereum/go-ethereum/rlp"
)

// A bad witness must not globally poison the canonical transaction identity.
// The selected hgtp/1 protocol keys requests by wrapper identity per connection.
func TestCompositionReviewBadWitnessDoesNotPoisonAnotherPeer(t *testing.T) {
	h, pool := dependencyHandler8504(t)
	good := proof8504.Transaction(0)
	witnesses := good.DependencyWitnesses8504()
	witnesses[0][100] ^= 1
	bad := good.WithDependencyWitnesses8504(witnesses)
	goodRaw, err := types.EncodeDependencyWrapper8504(good)
	if err != nil {
		t.Fatal(err)
	}
	badRaw, err := types.EncodeDependencyWrapper8504(bad)
	if err != nil {
		t.Fatal(err)
	}
	if good.Hash() != bad.Hash() || crypto.Keccak256Hash(goodRaw) == crypto.Keccak256Hash(badRaw) {
		t.Fatal("probe does not distinguish transaction and witness identity")
	}
	for i, raw := range [][]byte{badRaw, goodRaw} {
		left, right := p2p.MsgPipe()
		done := make(chan error, 1)
		go func() { done <- h.runDependencyPeer8504("composition-peer", left) }()
		status, err := right.ReadMsg()
		if err != nil {
			t.Fatal(err)
		}
		if err := right.WriteMsg(status); err != nil {
			t.Fatal(err)
		}
		write := func(code uint64, value any) {
			t.Helper()
			encoded, err := gethrlp.EncodeToBytes(value)
			if err != nil {
				t.Fatal(err)
			}
			if err := right.WriteMsg(p2p.Msg{Code: code, Size: uint32(len(encoded)), Payload: encoded}); err != nil {
				t.Fatal(err)
			}
		}
		write(dependencyAnnounce8504, []dependencyAnnouncement8504{{WrapperHash: crypto.Keccak256Hash(raw), TransactionHash: good.Hash(), Length: uint64(len(raw))}})
		request, err := right.ReadMsg()
		if err != nil {
			t.Fatal(err)
		}
		var req dependencyRequestPacket8504
		if request.Code != dependencyRequest8504 || gethrlp.DecodeBytes(request.Payload, &req) != nil || len(req.Hashes) != 1 {
			t.Fatal("missing exact wrapper request")
		}
		write(dependencyResponse8504, dependencyResponsePacket8504{ID: req.ID, Wrappers: []gethrlp.RawValue{raw}})
		if i == 0 {
			select {
			case err := <-done:
				if err == nil || pool.Get(good.Hash()) != nil {
					t.Fatal("bad witness admitted", err)
				}
				t.Logf("bad witness rejected without admission: %v", err)
			case <-time.After(3 * time.Second):
				t.Fatal("bad witness not rejected")
			}
		} else {
			deadline := time.Now().Add(3 * time.Second)
			for pool.Get(good.Hash()) == nil && time.Now().Before(deadline) {
				time.Sleep(time.Millisecond)
			}
			if pool.Get(good.Hash()) == nil {
				t.Fatal("earlier bad witness poisoned the valid copy")
			}
			t.Logf("valid witness admitted on another connection for unchanged transaction %s", good.Hash())
		}
		_ = left.Close()
		_ = right.Close()
		if i == 1 {
			select {
			case <-done:
			case <-time.After(time.Second):
				t.Fatal("peer did not stop")
			}
		}
	}
}
