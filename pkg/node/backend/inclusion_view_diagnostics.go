package backend

import (
	"crypto/sha256"
	"encoding/binary"
	"log/slog"
	"sort"

	"github.com/eth2030/eth2030/core/chain"
	"github.com/eth2030/eth2030/core/types"
)

// inclusionViewDigest is a local diagnostic identity, not a wire commitment.
// Compare exact raw-byte sets: arbitrary/malformed envelopes remain tolerated;
// ordering and repeated occurrences do not change the base omission verdict.
func inclusionViewDigest(list [][]byte) types.Hash {
	set := make(map[string]struct{}, len(list))
	for _, raw := range list {
		set[string(raw)] = struct{}{}
	}
	ordered := make([]string, 0, len(set))
	for raw := range set {
		ordered = append(ordered, raw)
	}
	sort.Strings(ordered)
	h := sha256.New()
	h.Write([]byte("eth2030/local-Bogota-IL-view/1"))
	var length [8]byte
	binary.BigEndian.PutUint64(length[:], uint64(len(ordered)))
	h.Write(length[:])
	for _, raw := range ordered {
		binary.BigEndian.PutUint64(length[:], uint64(len(raw)))
		h.Write(length[:])
		h.Write([]byte(raw))
	}
	var digest types.Hash
	copy(digest[:], h.Sum(nil))
	return digest
}

// Retention keeps the selected last-submitted-view behavior. Diagnostics do not
// adopt the unmerged first-view-wins error or change payload/FCU semantics.
func (b *EngineBackend) writeBogotaPayloadWithViewDiagnostic(hash types.Hash, record *chain.BogotaPayload) error {
	bc := b.node.Blockchain()
	previous, readErr := bc.ReadBogotaPayload(hash)
	if err := bc.WriteBogotaPayload(hash, record); err != nil {
		return err
	}
	if readErr != nil {
		slog.Warn("cannot inspect previous Bogota inclusion-list view", "blockHash", hash, "error", readErr)
		return nil
	}
	if previous.HasInclusionListView() && inclusionViewDigest(previous.InclusionList) != inclusionViewDigest(record.InclusionList) {
		slog.Warn("Bogota inclusion-list view changed for a known payload",
			"blockHash", hash, "previousView", inclusionViewDigest(previous.InclusionList),
			"currentView", inclusionViewDigest(record.InclusionList), "policy", "last-submitted-view")
	}
	return nil
}
