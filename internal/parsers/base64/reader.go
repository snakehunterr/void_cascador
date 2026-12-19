package base64

import "fmt"

type reader struct {
	data []byte
	pos  int
	err  error
}

func (b *reader) take(n int) int {
	if b.err != nil {
		return 0
	}
	if b.pos+n > len(b.data)*8 {
		b.err = fmt.Errorf("truncated layout at bit %d", b.pos)
		return 0
	}
	value := 0
	for range n {
		value = value<<1 | int((b.data[b.pos/8]>>(7-b.pos%8))&1)
		b.pos++
	}
	return value
}

func (b *reader) expect(n, want int) {
	if value := b.take(n); b.err == nil && value != want {
		b.err = fmt.Errorf("unexpected layout marker at bit %d", b.pos-n)
	}
}

func (b *reader) passage(door int, through bool) *Passage {
	id := b.take(6)
	if b.err != nil {
		return nil
	}
	if id >= len(corridors) || corridors[id].width == 0 {
		b.err = fmt.Errorf("unknown corridor ID %d at bit %d", id, b.pos-6)
		return nil
	}
	c := corridors[id]
	entry := b.take(c.width)
	if through {
		b.expect(1, 0)
		if exit := b.take(c.width); b.err == nil && exit == entry {
			b.err = fmt.Errorf("repeated door in corridor %d", id)
		}
	}
	return &Passage{Door: door, ID: id, Model: c.model}
}
