package ae

type shiftPipe struct {
	open bool
	tags map[int]int
}

func newShiftPipe() *shiftPipe {
	return &shiftPipe{open: true, tags: make(map[int]int, 4)}
}

func (p *shiftPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *shiftPipe) tag(i int, v int) {
	p.tags[i] = v
}

func sealShiftPipe(n int) {
	p := newShiftPipe()
	p.Close()
	p.tag(0, n)
}
