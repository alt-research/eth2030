package rawdb

import "io"

// fileDBWALReader coalesces nearby metadata reads without loading historical
// values. Offsets still refer to the immutable journal; skipping a large value
// reads only the bounded page containing the next record, never the gap.
type fileDBWALReader struct {
	source io.ReaderAt
	page   [64 << 10]byte
	offset int64
	count  int
}

func (r *fileDBWALReader) read(offset int64, out []byte) error {
	for len(out) > 0 {
		relative := offset - r.offset
		if relative < 0 || relative >= int64(r.count) {
			n, err := r.source.ReadAt(r.page[:], offset)
			if err != nil && err != io.EOF {
				return err
			}
			if n == 0 {
				if err != nil {
					return err
				}
				return io.ErrNoProgress
			}
			r.offset, r.count = offset, n
			relative = 0
		}
		n := copy(out, r.page[relative:r.count])
		out = out[n:]
		offset += int64(n)
	}
	return nil
}
