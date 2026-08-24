package mseq

type invPipe struct {
	open bool
	tags map[int]string
}

func newInvPipe() *invPipe {
	return &invPipe{open: true, tags: make(map[int]string, 4)}
}

func (p *invPipe) Close() {
	p.open = false
	p.tags = nil
}

func (p *invPipe) tag(i int, v string) {
	p.tags[i] = v
}

func sealInvPipe(n int) {
	p := newInvPipe()
	p.Close()
	p.tag(0, fmtInvN(n))
}

func fmtInvN(n int) string {
	if n <= 0 {
		return "empty"
	}
	return "ok"
}
