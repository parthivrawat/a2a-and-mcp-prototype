package vector

// Embedder produces fixed-size vectors from text (for storage and query).
type Embedder interface {
	// Embed returns a vector of Dimension() length for the given text.
	Embed(text string) ([]float32, error)
	// Dimension returns the vector dimension.
	Dimension() int
}
