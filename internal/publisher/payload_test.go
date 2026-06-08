package publisher

import "testing"

func TestFixedGeneratorReturnsConfiguredBytes(t *testing.T) {
	g, err := newGenerator(Config{Mode: PayloadFixed, FixedPayload: "abc"})
	if err != nil {
		t.Fatal(err)
	}
	if string(g.Generate()) != "abc" {
		t.Fatalf("want abc, got %q", g.Generate())
	}
}

func TestRandomGeneratorRespectsBounds(t *testing.T) {
	g, err := newGenerator(Config{Mode: PayloadRandom, MinSize: 5, MaxSize: 10})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		n := len(g.Generate())
		if n < 5 || n > 10 {
			t.Fatalf("size %d out of bounds [5,10]", n)
		}
	}
}

func TestRandomGeneratorRejectsBadBounds(t *testing.T) {
	if _, err := newGenerator(Config{Mode: PayloadRandom, MinSize: 10, MaxSize: 5}); err == nil {
		t.Fatal("expected error for min>max")
	}
}
