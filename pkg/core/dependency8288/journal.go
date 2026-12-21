package dependency8288

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/eth2030/eth2030/core/types"
)

const MaxJournalBytes = 96 << 20

// StoredWrapper is untrusted recovery input. Loading a checksum does not grant
// verification authority: replay must VerifyWrapper natively before Select.
type StoredWrapper struct {
	Wrapper   []byte
	ActiveIDs []types.Hash
}
type journalPayload struct {
	Version       uint32
	Profile       string
	Genesis       types.Hash
	SDKRevision   string
	ProofProtocol uint32
	VerifyingKey  types.Hash
	Records       []StoredWrapper
}
type journalEnvelope struct {
	Payload journalPayload
	SHA256  string
}

// MaxScheduledTransactions is local inventory capacity, never a wire limit.
const MaxScheduledTransactions = 1024

type Journal struct {
	scheduled bool
	public    bool
	path      string
	genesis   types.Hash
	mu        sync.Mutex
}

func NewJournal(path string, genesis types.Hash) (*Journal, error) {
	if path == "" || genesis == (types.Hash{}) {
		return nil, errors.New("journal requires an owned path and actual genesis hash")
	}
	return &Journal{path: path, genesis: genesis}, nil
}
func NewPublicJournal(path string, genesis types.Hash) (*Journal, error) {
	j, err := NewJournal(path, genesis)
	if err == nil {
		j.public = true
	}
	return j, err
}

// The on-disk schema, per-wrapper limits and signature checks are unchanged.
// A legacy reader fails closed on larger inventories without rewriting them.
func NewScheduledPublicJournal(path string, genesis types.Hash) (*Journal, error) {
	j, err := NewPublicJournal(path, genesis)
	if err == nil {
		j.scheduled = true
	}
	return j, err
}

func (j *Journal) payload(records []StoredWrapper) journalPayload {
	if j.public {
		return journalPayload{Version: 1, Profile: PublicProfile, Genesis: j.genesis, SDKRevision: PublicSDK, ProofProtocol: 6, VerifyingKey: types.HexToHash(PublicVK), Records: records}
	}
	return journalPayload{Version: 1, Profile: Profile, Genesis: j.genesis, SDKRevision: LeanVMRevision, ProofProtocol: ProofProtocol, VerifyingKey: types.HexToHash(VerificationKeyHex), Records: records}
}

func (j *Journal) canonicalRecords(input []StoredWrapper) ([]StoredWrapper, error) {
	limit := MaxWrapperTransactions
	if j.scheduled {
		limit = MaxScheduledTransactions
	}
	if len(input) > limit {
		return nil, errors.New("journal record budget")
	}
	records := make([]StoredWrapper, len(input))
	seen := make(map[types.Hash]struct{})
	var retained uint64
	for i, record := range input {
		if len(record.ActiveIDs) == 0 || len(record.ActiveIDs) > MaxWrapperTransactions || len(record.Wrapper) == 0 || len(record.Wrapper) > MaxWrapperBytes {
			return nil, errors.New("journal record shape")
		}
		var w Wrapper
		var err error
		if j.public {
			var raw wrapperWire
			raw, _, err = decodePublicWrapper(record.Wrapper)
			w.Transactions = raw.Transactions
		} else {
			w, err = DecodeWrapper(record.Wrapper)
		}
		if err != nil {
			return nil, err
		}
		for _, wire := range w.Transactions {
			if len(wire) == 32 {
				return nil, errors.New("journal cannot depend on an external transaction reference")
			}
		}
		retained += uint64(len(record.Wrapper))
		if retained > 64<<20 {
			return nil, errors.New("journal retained byte budget")
		}
		ids := append([]types.Hash(nil), record.ActiveIDs...)
		sort.Slice(ids, func(a, b int) bool { return bytes.Compare(ids[a][:], ids[b][:]) < 0 })
		for _, id := range ids {
			if _, ok := seen[id]; ok {
				return nil, errors.New("duplicate active journal ID")
			}
			seen[id] = struct{}{}
		}
		if len(seen) > limit {
			return nil, errors.New("journal active transaction budget")
		}
		records[i] = StoredWrapper{Wrapper: bytes.Clone(record.Wrapper), ActiveIDs: ids}
	}
	digests := make(map[*byte][32]byte, len(records))
	for _, record := range records {
		digests[&record.Wrapper[0]] = sha256.Sum256(record.Wrapper)
	}
	sort.Slice(records, func(a, b int) bool {
		ah, bh := digests[&records[a].Wrapper[0]], digests[&records[b].Wrapper[0]]
		return bytes.Compare(ah[:], bh[:]) < 0
	})
	return records, nil
}
func checksum(payload journalPayload) (string, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

func (j *Journal) Commit(input []StoredWrapper) error {
	records, err := j.canonicalRecords(input)
	if err != nil {
		return err
	}
	payload := j.payload(records)
	sum, err := checksum(payload)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(journalEnvelope{Payload: payload, SHA256: sum})
	if err != nil {
		return err
	}
	if len(raw) > MaxJournalBytes {
		return errors.New("journal byte budget")
	}
	j.mu.Lock()
	defer j.mu.Unlock()
	if info, err := os.Lstat(j.path); err == nil && (!info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0) {
		return errors.New("journal path is not an owned regular file")
	} else if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	parent := filepath.Dir(j.path)
	if err = os.MkdirAll(parent, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(parent, ".mode5-journal-")
	if err != nil {
		return err
	}
	name := file.Name()
	defer os.Remove(name)
	if _, err = file.Write(raw); err == nil {
		err = file.Sync()
	}
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Rename(name, j.path); err != nil {
		return err
	}
	dir, err := os.Open(parent)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}

func (j *Journal) Load() ([]StoredWrapper, error) {
	j.mu.Lock()
	defer j.mu.Unlock()
	info, err := os.Lstat(j.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() > MaxJournalBytes {
		return nil, errors.New("journal file shape/budget")
	}
	file, err := os.Open(j.path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, MaxJournalBytes+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxJournalBytes {
		return nil, errors.New("journal byte budget")
	}
	var envelope journalEnvelope
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.DisallowUnknownFields()
	if err = decoder.Decode(&envelope); err != nil {
		return nil, err
	}
	var extra any
	if decoder.Decode(&extra) != io.EOF {
		return nil, errors.New("trailing journal JSON")
	}
	p := envelope.Payload
	expected := j.payload(nil)
	if p.Version != expected.Version || p.Profile != expected.Profile || p.Genesis != expected.Genesis || p.SDKRevision != expected.SDKRevision || p.ProofProtocol != expected.ProofProtocol || p.VerifyingKey != expected.VerifyingKey {
		return nil, errors.New("journal genesis/profile/SDK/VK binding differs")
	}
	sum, err := checksum(p)
	if err != nil || sum != envelope.SHA256 {
		return nil, errors.New("journal checksum differs")
	}
	return j.canonicalRecords(p.Records)
}
