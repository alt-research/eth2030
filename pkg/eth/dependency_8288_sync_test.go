package eth

import (
	"bytes"
	"context"
	"math/big"
	"sync"
	"testing"
	"time"

	"github.com/eth2030/eth2030/core/types"
	"github.com/eth2030/eth2030/crypto"
	"github.com/eth2030/eth2030/p2p"
)

// Exercise the real serving quota and correlated response path. No clock,
// admission policy, proof commitment or message parser is replaced.
func TestPQ8288HistoricalProofDownloadsRespectServingQuota(t *testing.T) {
	proof := []byte("synthetic-historical-proof-wire-integrity")
	commitment := crypto.Keccak256Hash(proof)
	header := &types.Header{Number: big.NewInt(1), DependencyProofHash: &commitment, BlockDepsHash: &commitment}
	source := &proofChain8288{mockBlockchain: newMockBlockchain(), proofs: map[types.Hash][]byte{header.Hash(): proof}}
	server := NewHandler(source, newMockTxPool(), 1)
	server.EnablePQ8288Protocol(true)
	client := NewHandler(newMockBlockchain(), newMockTxPool(), 1)
	client.EnablePQ8288Protocol(true)
	a, b := p2p.MsgPipe()
	defer a.Close()
	defer b.Close()
	remote := NewEthPeer(p2p.NewPeer("source", "127.0.0.1:1", nil), a)
	remote.Peer().SetVersion(ETH74)
	inbound := NewEthPeer(p2p.NewPeer("downloader", "127.0.0.1:2", nil), b)
	inbound.Peer().SetVersion(ETH74)
	done := make(chan struct{}, 2)
	go func() {
		defer func() { done <- struct{}{} }()
		for {
			m, e := b.ReadMsg()
			if e != nil {
				return
			}
			if e = server.HandleMsg(inbound, m); e != nil {
				t.Error(e)
				return
			}
		}
	}()
	go func() {
		defer func() { done <- struct{}{} }()
		for {
			m, e := a.ReadMsg()
			if e != nil {
				return
			}
			if e = client.HandleMsg(remote, m); e != nil {
				t.Error(e)
				return
			}
		}
	}()
	defer func() { a.Close(); b.Close(); <-done; <-done }()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got, e := client.fetchPeerDependencyProof(ctx, remote, header)
			if e != nil {
				t.Error(e)
			} else if !bytes.Equal(got, proof) {
				t.Error("historical proof changed")
			}
		}()
	}
	wg.Wait()
}

func TestPQ8288ProofDownloadWaitIsCancellable(t *testing.T) {
	for _, stage := range []string{"queued", "cooldown", "disconnected"} {
		t.Run(stage, func(t *testing.T) {
			a, b := p2p.MsgPipe()
			defer a.Close()
			defer b.Close()
			peer := NewEthPeer(p2p.NewPeer("cancel", "127.0.0.1:1", nil), a)
			release, err := peer.acquireProofFetch(context.Background())
			if err != nil {
				t.Fatal(err)
			}
			if stage != "queued" {
				release()
			}
			if stage == "disconnected" {
				close(peer.done)
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if stage == "disconnected" {
				ctx = context.Background()
			}
			if unlock, err := peer.acquireProofFetch(ctx); err == nil {
				unlock()
				t.Fatal("cancelled download acquired a request slot")
			}
			if stage == "queued" {
				release()
			}
			if stage != "disconnected" {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				defer cancel()
				unlock, err := peer.acquireProofFetch(ctx)
				if err != nil {
					t.Fatal("cancelled wait retained slot", err)
				}
				unlock()
			}
		})
	}
}
