package publisher

import (
	"errors"
	"math/rand"
	"sync"
)

type generator interface{ Generate() []byte }

func newGenerator(cfg Config) (generator, error) {
	switch cfg.Mode {
	case PayloadFixed:
		return fixedGen{data: []byte(cfg.FixedPayload)}, nil
	case PayloadRandom:
		if cfg.MinSize < 0 || cfg.MaxSize < cfg.MinSize {
			return nil, errors.New("invalid random bounds: require 0 <= MinSize <= MaxSize")
		}
		return &randomGen{min: cfg.MinSize, max: cfg.MaxSize, rnd: rand.New(rand.NewSource(rand.Int63()))}, nil
	default:
		return nil, errors.New("unknown payload mode: " + string(cfg.Mode))
	}
}

type fixedGen struct{ data []byte }

func (g fixedGen) Generate() []byte { return g.data }

type randomGen struct {
	min, max int
	mu       sync.Mutex
	rnd      *rand.Rand
}

func (g *randomGen) Generate() []byte {
	g.mu.Lock()
	defer g.mu.Unlock()
	size := g.min
	if g.max > g.min {
		size += g.rnd.Intn(g.max - g.min + 1)
	}
	b := make([]byte, size)
	for i := range b {
		b[i] = byte('A' + g.rnd.Intn(26))
	}
	return b
}
