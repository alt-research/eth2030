package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

type endpoint string
type network [2]endpoint

// Only local operator RPCs. Never follow a redirect carrying a signed wrapper.
var client = &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func nodes(primary, peer string) (network, error) {
	for _, addr := range []string{primary, peer} {
		u, err := url.Parse(addr)
		if err != nil || u.Scheme != "http" || !net.ParseIP(u.Hostname()).IsLoopback() || u.Port() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != "" && u.Path != "/" {
			return network{}, errors.New("use local http://127.0.0.1:PORT endpoints")
		}
	}
	if strings.TrimSuffix(primary, "/") == strings.TrimSuffix(peer, "/") {
		return network{}, errors.New("supply two distinct EL endpoints")
	}
	return network{endpoint(primary), endpoint(peer)}, nil
}

var limited = errors.New("RPC rate limited")

// Only reads may retry. A failed write always goes through durable recovery.
func (ep endpoint) call(ctx context.Context, result any, method string, args ...any) error {
	for attempt := 0; ; attempt++ {
		err := ep.once(ctx, result, method, args...)
		if !errors.Is(err, limited) || attempt >= 3 || !(method == "eth_chainId" || strings.HasPrefix(method, "eth_get")) {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After((200 * time.Millisecond) << attempt):
		}
	}
}

func (ep endpoint) once(ctx context.Context, result any, method string, args ...any) error {
	if args == nil {
		args = []any{}
	}
	body, err := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": 1, "method": method, "params": args})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", string(ep), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	response, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", method, err)
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusTooManyRequests {
		return fmt.Errorf("%s %s: HTTP 429: %w", ep, method, limited)
	}
	if response.StatusCode != 200 {
		return fmt.Errorf("%s %s: HTTP %d", ep, method, response.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(response.Body, 4<<20))
	if err != nil {
		return err
	}
	var envelope struct {
		JSONRPC string
		ID      int
		Error   *struct {
			Code    int
			Message string
		}
		Result json.RawMessage
	}
	if json.Unmarshal(raw, &envelope) != nil || envelope.JSONRPC != "2.0" || envelope.ID != 1 {
		return fmt.Errorf("%s: invalid RPC response", method)
	}
	if envelope.Error != nil {
		return fmt.Errorf("%s %s: RPC %d %.240q", ep, method, envelope.Error.Code, envelope.Error.Message)
	}
	if string(envelope.Result) == "null" && method != "eth_getTransactionReceipt" && method != "eth_getTransactionByHash" || json.Unmarshal(envelope.Result, result) != nil {
		return fmt.Errorf("%s: invalid RPC result", method)
	}
	return nil
}

type header struct {
	Hash         string
	Number       hexutil.Uint64
	BaseFee      *hexutil.Big `json:"baseFeePerGas"`
	Transactions []string
}

func (n network) check(ctx context.Context, genesis types.Hash) error {
	for _, ep := range n {
		var id hexutil.Uint64
		if err := ep.call(ctx, &id, "eth_chainId"); err != nil {
			return err
		}
		var h header
		if err := ep.call(ctx, &h, "eth_getBlockByNumber", "0x0", false); err != nil {
			return err
		}
		if id != chainID || h.Hash != genesis.Hex() || h.Number != 0 {
			return fmt.Errorf("%s: wrong chain or genesis", ep)
		}
	}
	return nil
}

// RC3 maps pending to the canonical head. Use one writer and never issue a
// second batch until both ELs have imported every transaction of the first.
func (n network) prepare(ctx context.Context, st *state, fee *big.Int) ([]*types.Transaction, []uint64, error) {
	txs := make([]*types.Transaction, len(st.Wallets))
	nonces := make([]uint64, len(txs))
	for j, ep := range n {
		var h header
		if err := ep.call(ctx, &h, "eth_getBlockByNumber", "latest", false); err != nil {
			return nil, nil, err
		}
		if h.BaseFee == nil {
			return nil, nil, errors.New("missing base fee")
		}
		tag := hexutil.EncodeUint64(uint64(h.Number))
		for i, w := range st.Wallets {
			addr := hexData(w.Address[:])
			var code string
			if err := ep.call(ctx, &code, "eth_getCode", addr, tag); err != nil {
				return nil, nil, err
			}
			if code != walletCode(w) {
				return nil, nil, fmt.Errorf("%s: wrong wallet code or public key at %s", ep, addr)
			}
			var balance hexutil.Big
			if err := ep.call(ctx, &balance, "eth_getBalance", addr, tag); err != nil {
				return nil, nil, err
			}
			if balance.ToInt().Cmp(fee) < 0 {
				return nil, nil, fmt.Errorf("%s: balance below fee budget at %s", ep, addr)
			}
			var nonce hexutil.Uint64
			if err := ep.call(ctx, &nonce, "eth_getTransactionCount", addr, tag); err != nil {
				return nil, nil, err
			}
			if j == 1 && nonces[i] != uint64(nonce) {
				return nil, nil, fmt.Errorf("EL nonce disagreement at %s", addr)
			}
			if len(st.Next) > 0 && uint64(nonce) < st.Next[i] {
				return nil, nil, fmt.Errorf("nonce regression at %s, reconcile the chain", addr)
			}
			nonces[i] = uint64(nonce)
			tx, err := candidate(w, uint64(nonce), fee)
			if err != nil {
				return nil, nil, err
			}
			if _, err = tx.Inner().(*types.FrameTx8141).Payment(h.BaseFee.ToInt(), big.NewInt(0)); err != nil {
				return nil, nil, fmt.Errorf("fee budget at %s: %w", addr, err)
			}
			txs[i] = tx
		}
	}
	return txs, nonces, nil
}

func idsOf(batch *submission) []string {
	ids := make([]string, len(batch.IDs))
	for i, id := range batch.IDs {
		ids[i] = id.Hex()
	}
	return ids
}

func (ep endpoint) submit(ctx context.Context, batch *submission) error {
	var ids []string
	if err := ep.call(ctx, &ids, "eth_sendDependencyWrapper8288", hexData(batch.Wire)); err != nil {
		return err
	}
	if !slices.Equal(ids, idsOf(batch)) {
		return errors.New("RPC did not acknowledge the exact ordered transaction IDs")
	}
	return nil
}

type receipt struct {
	TransactionHash, BlockHash, Status string
	BlockNumber                        hexutil.Uint64
}

// A partial result remains pending. Never synthesize success from nonce movement.
func (n network) confirmed(ctx context.Context, batch *submission) (bool, error) {
	type block struct {
		hash string
		ids  []string
	}
	blocks := make(map[hexutil.Uint64]block)
	for _, id := range idsOf(batch) {
		var first receipt
		for j, ep := range n {
			var r *receipt
			if err := ep.call(ctx, &r, "eth_getTransactionReceipt", id); err != nil {
				return false, err
			}
			if r == nil {
				return false, nil
			}
			if _, err := data(r.BlockHash, 32); err != nil || r.TransactionHash != id || r.BlockNumber == 0 || r.Status != "0x1" {
				return false, fmt.Errorf("failed or invalid receipt for %s on %s", id, ep)
			}
			if j == 1 && *r != first {
				return false, fmt.Errorf("EL receipt disagreement for %s", id)
			}
			first = *r
		}
		if old, ok := blocks[first.BlockNumber]; ok && old.hash != first.BlockHash {
			return false, errors.New("conflicting block hashes")
		}
		blocks[first.BlockNumber] = block{first.BlockHash, append(blocks[first.BlockNumber].ids, id)}
	}
	for number, want := range blocks {
		for _, ep := range n {
			var h header
			if err := ep.call(ctx, &h, "eth_getBlockByNumber", hexutil.EncodeUint64(uint64(number)), false); err != nil {
				return false, err
			}
			if h.Hash != want.hash || h.Number != number {
				return false, errors.New("receipt block no longer canonical")
			}
			for _, id := range want.ids {
				if !slices.Contains(h.Transactions, id) {
					return false, fmt.Errorf("canonical block missing transaction %s", id)
				}
			}
		}
	}
	return true, nil
}

// Resend only on an explicit request, preserving every original signed byte.
func (n network) rebroadcast(ctx context.Context, st *state) error {
	for _, ep := range n {
		for _, id := range idsOf(st.Pending) {
			var r *receipt
			if err := ep.call(ctx, &r, "eth_getTransactionReceipt", id); err != nil {
				return err
			}
			if r != nil {
				return errors.New("receipt already visible, use read-only resume")
			}
			var tx json.RawMessage
			if err := ep.call(ctx, &tx, "eth_getTransactionByHash", id); err != nil {
				return err
			}
			if string(tx) != "null" {
				return errors.New("transaction already visible, use read-only resume")
			}
		}
		for i, w := range st.Wallets {
			var nonce hexutil.Uint64
			if err := ep.call(ctx, &nonce, "eth_getTransactionCount", hexData(w.Address[:]), "latest"); err != nil {
				return err
			}
			if uint64(nonce) != st.Pending.Nonces[i] {
				return errors.New("nonce changed; cannot rebroadcast")
			}
		}
	}
	return n[0].submit(ctx, st.Pending)
}
