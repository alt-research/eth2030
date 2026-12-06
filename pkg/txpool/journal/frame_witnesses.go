package journal

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
	"os"

	"github.com/eth2030/eth2030/core/types"
)

// LookupFrameWitnesses reads only requested locally admitted Frame records.
// Entry.Hash is journal metadata: the caller must bind its network profile and
// check the resulting transaction ID and ordinary admission rules before use.
// Oversized unrelated/blob lines are streamed past without buffering them.
func (j *TxJournal) LookupFrameWitnesses(wanted map[types.Hash]struct{}) (map[types.Hash]*types.Transaction, error) {
	const maxRawBytes = 128 * 1024 // Public Frame pool transaction bound.
	const maxLineBytes = 2*maxRawBytes + 8192
	const maxResultBytes = 64 << 20
	result := make(map[types.Hash]*types.Transaction)
	sizes := make(map[types.Hash]int)
	if len(wanted) == 0 {
		return result, nil
	}
	if len(wanted) > 8192 {
		return result, errors.New("Frame witness lookup count budget")
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if j.closed {
		return result, ErrJournalClosed
	}
	file, err := os.Open(j.path)
	if err != nil {
		return result, err
	}
	defer file.Close()
	reader := bufio.NewReaderSize(file, 8192)
	var line []byte
	oversized := false
	total := 0
	for {
		fragment, prefix, err := reader.ReadLine()
		if err != nil && err != io.EOF {
			return result, err
		}
		if len(fragment) > maxLineBytes-len(line) {
			oversized = true
		}
		if !oversized {
			line = append(line, fragment...)
		}
		if !prefix {
			if !oversized && len(line) > 0 {
				var entry JournalEntry
				if json.Unmarshal(line, &entry) == nil && entry.Local && len(entry.TxRLP) <= maxRawBytes {
					if _, needed := wanted[entry.Hash]; needed {
						transaction, decodeErr := types.DecodePooledTransaction(entry.TxRLP)
						if decodeErr == nil && transaction.Type() == types.FrameTxType {
							if len(entry.TxRLP) > maxResultBytes-total+sizes[entry.Hash] {
								return result, errors.New("Frame witness lookup byte budget")
							}
							total += len(entry.TxRLP) - sizes[entry.Hash]
							sizes[entry.Hash] = len(entry.TxRLP)
							result[entry.Hash] = transaction
						}
					}
				}
			}
			line = line[:0]
			oversized = false
		}
		if err == io.EOF {
			return result, nil
		}
	}
}
