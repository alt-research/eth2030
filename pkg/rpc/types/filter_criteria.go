package rpctypes

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/eth2030/eth2030/core/types"
	"github.com/ethereum/go-ethereum/common/hexutil"
)

// UnmarshalJSON implements the EIP-1474 address and topic alternatives and the
// EIP-234 hash/range exclusion. Null topic positions are wildcards.
func (c *FilterCriteria) UnmarshalJSON(raw []byte) error {
	if raw = bytes.TrimSpace(raw); len(raw) == 0 || raw[0] != '{' {
		return fmt.Errorf("filter criteria must be an object")
	}
	var input struct {
		BlockHash *string           `json:"blockHash"`
		FromBlock *BlockNumber      `json:"fromBlock"`
		ToBlock   *BlockNumber      `json:"toBlock"`
		Address   json.RawMessage   `json:"address"`
		Topics    []json.RawMessage `json:"topics"`
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return err
	}
	result := FilterCriteria{FromBlock: input.FromBlock, ToBlock: input.ToBlock}
	check := func(text string, size int) error {
		value, err := hexutil.Decode(text)
		if err != nil || len(value) != size {
			return fmt.Errorf("filter requires %d-byte hexadecimal DATA", size)
		}
		return nil
	}
	if input.BlockHash != nil {
		if input.FromBlock != nil || input.ToBlock != nil {
			return fmt.Errorf("blockHash is mutually exclusive with fromBlock/toBlock")
		}
		if err := check(*input.BlockHash, 32); err != nil {
			return err
		}
		hash := types.HexToHash(*input.BlockHash)
		result.BlockHash = &hash
	}
	if len(input.Address) > 0 && !bytes.Equal(input.Address, []byte("null")) {
		var single string
		if json.Unmarshal(input.Address, &single) == nil {
			result.Addresses = []string{single}
		} else if err := json.Unmarshal(input.Address, &result.Addresses); err != nil {
			return err
		}
		for _, address := range result.Addresses {
			if err := check(address, 20); err != nil {
				return err
			}
		}
	}
	if len(input.Topics) > 4 {
		return fmt.Errorf("at most four topic positions are allowed")
	}
	for _, position := range input.Topics {
		var alternatives []json.RawMessage
		if bytes.Equal(position, []byte("null")) {
			result.Topics = append(result.Topics, nil)
			continue
		}
		if len(position) > 0 && position[0] == '[' {
			if err := json.Unmarshal(position, &alternatives); err != nil {
				return err
			}
		} else {
			alternatives = []json.RawMessage{position}
		}
		var topics []string
		wildcard := false
		for _, alternative := range alternatives {
			if bytes.Equal(alternative, []byte("null")) {
				wildcard = true
				continue
			}
			var topic string
			if err := json.Unmarshal(alternative, &topic); err != nil {
				return err
			}
			if err := check(topic, 32); err != nil {
				return err
			}
			topics = append(topics, topic)
		}
		if wildcard {
			topics = nil
		}
		result.Topics = append(result.Topics, topics)
	}
	*c = result
	return nil
}
