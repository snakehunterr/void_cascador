package stream

import (
	"bytes"
	"fmt"
	"os"
	"strings"
)

type Stream struct {
	info     os.FileInfo
	offset   int64
	anchor   []byte
	partial  []byte
	skipping bool
}

func (s *Stream) Feed(b []byte, emit func(string)) {
	for len(b) > 0 {
		part, rest, complete := bytes.Cut(b, []byte{'\n'})
		if len(s.partial)+len(part) > maxLineSize {
			s.skipping = true
		}
		if !s.skipping {
			s.partial = append(s.partial, part...)
		}
		if complete {
			if !s.skipping {
				emit(strings.TrimSuffix(string(s.partial), "\r"))
			}
			s.partial = s.partial[:0]
			s.skipping = false
		}
		b = rest
	}
}

func (s *Stream) Read(path string, buf []byte) (n int, reset bool, err error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, false, err
	}
	if !info.Mode().IsRegular() {
		return 0, false, fmt.Errorf("expected a regular file")
	}
	if s.info != nil && os.SameFile(s.info, info) && info.Size() == s.offset && info.ModTime() == s.info.ModTime() {
		return 0, false, nil
	}
	f, err := openGameLog(path)
	if err != nil {
		return 0, false, err
	}
	defer f.Close()
	info, err = f.Stat()
	if err != nil {
		return 0, false, err
	}
	reset = s.info != nil && (!os.SameFile(s.info, info) || info.Size() < s.offset)
	if !reset && len(s.anchor) > 0 {
		check := buf[:len(s.anchor)]
		if _, err = f.ReadAt(check, s.offset-int64(len(check))); err != nil {
			return 0, false, err
		}
		reset = !bytes.Equal(check, s.anchor)
	}
	off := s.offset
	if reset {
		off = 0
	}
	n, err = f.ReadAt(buf[:min(int64(len(buf)), info.Size()-off)], off)
	if err != nil {
		return 0, false, err
	}
	if reset {
		*s = Stream{}
	}
	s.info = info
	s.offset = off + int64(n)
	if n > 0 {
		s.anchor = append(s.anchor[:0], buf[max(0, n-anchorSize):n]...)
	}
	return n, reset, nil
}

func HistorySize(path string) int64 {
	if info, err := os.Stat(path); err == nil {
		return info.Size()
	}
	return 0
}

func (s *Stream) AtEnd() bool { return s.info != nil && s.offset == s.info.Size() }

const maxLineSize = 1 << 20
const anchorSize = 64
