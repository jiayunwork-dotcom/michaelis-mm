package inhibit

// kmPipe carries apparent-Km tags alongside a closed flag for the
// competitive half-saturation point.
type kmPipe struct {
	closed bool
	tags   map[string]float64
}

func newKmPipe() *kmPipe {
	return &kmPipe{tags: map[string]float64{}}
}

func (p *kmPipe) Close() {
	p.closed = true
	p.tags = nil
}

func (p *kmPipe) tagKm(name string, km float64) {
	p.tags[name] = km
}

func sealKmPipe(kmApp float64) {
	p := newKmPipe()
	defer p.Close()
	p.Close()
	p.tagKm("km_app", kmApp)
}
