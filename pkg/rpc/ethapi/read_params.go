package ethapi

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ethereum/go-ethereum/common/hexutil"
)

// Validate wire values before permissive internal HexToAddress/HexToHash helpers
// can pad, truncate, or replace malformed input with a different lookup key.
func validateReadParams(req *Request) error {
	fixed := func(index, size int) error {
		if len(req.Params) <= index {
			return nil
		}
		var text string
		if err := json.Unmarshal(req.Params[index], &text); err != nil {
			return err
		}
		raw, err := hexutil.Decode(text)
		if err != nil || len(raw) != size {
			return fmt.Errorf("parameter %d must be %d-byte hexadecimal DATA", index, size)
		}
		return nil
	}
	switch req.Method {
	case "eth_getBalance", "eth_getTransactionCount", "eth_getCode", "eth_getStorageAt", "eth_getProof":
		if err := fixed(0, 20); err != nil {
			return err
		}
	case "eth_getBlockAggregation8288", "eth_getBlockByHash", "eth_getHeaderByHash", "eth_getTransactionByHash", "eth_getTransactionReceipt", "eth_getTransactionByBlockHashAndIndex", "eth_getBlockTransactionCountByHash", "eth_getUncleCountByBlockHash", "eth_getUncleByBlockHashAndIndex":
		if err := fixed(0, 32); err != nil {
			return err
		}
	}
	if (req.Method == "eth_getBlockByHash" || req.Method == "eth_getBlockByNumber") && len(req.Params) > 1 {
		var full *bool
		if err := json.Unmarshal(req.Params[1], &full); err != nil || full == nil {
			return fmt.Errorf("fullTx must be a boolean")
		}
	}
	if req.Method == "eth_getBlockByNumber" && len(req.Params) > 0 {
		var text string
		if json.Unmarshal(req.Params[0], &text) == nil && strings.HasPrefix(text, "0x") {
			if _, err := hexutil.DecodeUint64(text); err != nil {
				return fmt.Errorf("invalid block number QUANTITY: %w", err)
			}
		}
	}
	if req.Method == "eth_getStorageAt" && len(req.Params) > 1 {
		var text string
		if err := json.Unmarshal(req.Params[1], &text); err != nil {
			return err
		}
		if err := validateStorageKey(text); err != nil {
			return err
		}
	}
	if req.Method == "eth_getProof" && len(req.Params) > 1 {
		var keys []string
		if err := json.Unmarshal(req.Params[1], &keys); err != nil {
			return err
		}
		for _, key := range keys {
			if err := validateStorageKey(key); err != nil {
				return err
			}
		}
	}
	if req.Method == "web3_sha3" && len(req.Params) > 0 {
		var text string
		if err := json.Unmarshal(req.Params[0], &text); err != nil {
			return err
		}
		if _, err := hexutil.Decode(text); err != nil {
			return fmt.Errorf("invalid DATA: %w", err)
		}
	}
	return nil
}

func validateStorageKey(text string) error {
	// Accept the usual quantity and left-padded 32-byte storage-key forms.
	if !strings.HasPrefix(text, "0x") || len(text) < 3 || len(text) > 66 {
		return fmt.Errorf("storage key must be a hexadecimal value of at most 32 bytes")
	}
	for _, c := range text[2:] {
		if !(c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F') {
			return fmt.Errorf("invalid hexadecimal storage key")
		}
	}
	return nil
}
