package objectstore

import (
	"context"
	"errors"
	"fmt"
	"io"
)

const partSize = 64 << 10

// Parts reads a file here and there without fetching all of it. It keeps only the part it read last, and is not for
// several readers at once.
type Parts struct {
	Size  int64
	ctx   context.Context
	store *S3
	key   string
	start int64
	part  []byte
}

// Parts opens a file. That fetches its start, which also says how large it is.
func (s *S3) Parts(ctx context.Context, key string) (*Parts, error) {
	p := &Parts{ctx: ctx, store: s, key: key}
	return p, p.fetch(0)
}

func (p *Parts) fetch(start int64) error {
	resp, err := p.store.GetRange(p.ctx, p.key, start, start+partSize-1)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var from, to, size int64
	if _, err := fmt.Sscanf(resp.Header.Get("Content-Range"), "bytes %d-%d/%d", &from, &to, &size); err != nil || from != start || size <= start {
		return errors.New("S3 did not answer with the part of the file that was asked for")
	}
	part := make([]byte, min(partSize, size-start))
	if _, err := io.ReadFull(resp.Body, part); err != nil {
		return fmt.Errorf("S3 sent only a part of what was asked for: %v", err)
	}
	p.Size, p.start, p.part = size, start, part
	return nil
}

func (p *Parts) ReadAt(b []byte, at int64) (int, error) {
	done := 0
	for done < len(b) {
		next := at + int64(done)
		if next >= p.Size {
			return done, io.EOF
		}
		if next < p.start || next >= p.start+int64(len(p.part)) {
			if err := p.fetch(next - next%partSize); err != nil {
				return done, err
			}
		}
		done += copy(b[done:], p.part[next-p.start:])
	}
	return done, nil
}
