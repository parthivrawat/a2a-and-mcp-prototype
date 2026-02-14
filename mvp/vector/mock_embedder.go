package vector

import (
	"hash/fnv"
	"math"
)

// MockEmbedder produces deterministic pseudo-embeddings from text (MVP only).
// Replace with a real embedding API (e.g. OpenAI) for production.
type MockEmbedder struct {
	dim int
}

// NewMockEmbedder returns an embedder with the given dimension.
func NewMockEmbedder(dimension int) *MockEmbedder {
	if dimension <= 0 {
		dimension = 1536
	}
	return &MockEmbedder{dim: dimension}
}

// Dimension returns the vector dimension.
func (e *MockEmbedder) Dimension() int { return e.dim }

// Embed returns a deterministic vector derived from the text hash.
func (e *MockEmbedder) Embed(text string) ([]float32, error) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(text))
	seed := h.Sum64()
	r := &mockRand{state: seed}
	out := make([]float32, e.dim)
	norm := float64(0)
	for i := 0; i < e.dim; i++ {
		v := float32(r.nextNorm())
		out[i] = v
		norm += float64(v) * float64(v)
	}
	norm = math.Sqrt(norm)
	if norm > 0 {
		for i := range out {
			out[i] /= float32(norm)
		}
	}
	return out, nil
}

type mockRand struct{ state uint64 }

func (r *mockRand) nextNorm() float64 {
	// simple LCG then Box-Muller–style normal approx
	r.state = r.state*6364136223846793005 + 1442695040888963407
	u := float64(r.state%10000) / 10000
	if u <= 0 {
		u = 1e-6
	}
	return math.Sqrt(-2*math.Log(u)) * math.Cos(2*math.Pi*float64(r.state%10000)/10000)
}
