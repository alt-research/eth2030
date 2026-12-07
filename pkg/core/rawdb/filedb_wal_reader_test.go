package rawdb

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type countedWALReader struct {
	source  io.ReaderAt
	reads   int
	largest int
}

func (r *countedWALReader) ReadAt(p []byte, offset int64) (int, error) {
	r.reads++
	r.largest = max(r.largest, len(p))
	return r.source.ReadAt(p, offset)
}
func TestFileDBWALReaderSkipsHistoricalValuesAndPreservesBoundaries(t *testing.T) {
	raw := bytes.Repeat([]byte{0x39}, 2<<20)
	raw[len(raw)-1] = 0xa5
	source := &countedWALReader{source: bytes.NewReader(raw)}
	reader := &fileDBWALReader{source: source}
	for _, offset := range []int64{0, 1, 5, 12, 1 << 20, (1 << 20) + 1} {
		var out [4]byte
		if err := reader.read(offset, out[:]); err != nil || !bytes.Equal(out[:], raw[offset:offset+4]) {
			t.Fatal(offset, err)
		}
	}
	if source.reads != 2 || source.largest != 64<<10 {
		t.Fatal("historical value bytes loaded or metadata not coalesced", source.reads, source.largest)
	}
	// Span a cached page and a partial final page, then revisit older metadata.
	for _, offset := range []int64{(1 << 20) + (64 << 10) - 2, int64(len(raw)) - 5, 0} {
		var out [5]byte
		if err := reader.read(offset, out[:]); err != nil || !bytes.Equal(out[:], raw[offset:offset+5]) {
			t.Fatal(offset, err)
		}
	}
	var out [2]byte
	if err := reader.read(int64(len(raw))-1, out[:]); !errors.Is(err, io.EOF) {
		t.Fatal("truncation hidden", err)
	}
}

type failedWALReader struct {
	err error
	n   int
}

func (r failedWALReader) ReadAt(p []byte, offset int64) (int, error) { return r.n, r.err }
func TestFileDBWALReaderNeverHidesStorageFailure(t *testing.T) {
	failure := errors.New("storage failed")
	for _, source := range []failedWALReader{{failure, 0}, {failure, 1}, {nil, 0}} {
		reader := &fileDBWALReader{source: source}
		var out [1]byte
		want := source.err
		if want == nil {
			want = io.ErrNoProgress
		}
		if err := reader.read(0, out[:]); !errors.Is(err, want) {
			t.Fatal("read error hidden", err)
		}
	}
}
