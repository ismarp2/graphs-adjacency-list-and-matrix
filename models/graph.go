package models

// Graph is a common interface to support operations on both adjacency list and matrix representations.
// Vertices are addressed by integer indices [0..n-1]. Each vertex can have a string label.
// Edges can be directed or undirected, and weighted or unweighted.
// For unweighted graphs, weight 1.0 is assumed for present edges.

type Graph interface {
	// Basics
	VertexCount() int
	IsDirected() bool
	IsWeighted() bool

	// Vertex operations
	InsertVertex(label string) bool
	RemoveVertex(index int) bool
	LabelOf(index int) (string, error)

	// Edge operations
	InsertEdge(u, v int, weight float64) bool
	RemoveEdge(u, v int) bool
	ExistsEdge(u, v int) bool
	EdgeWeight(u, v int) (float64, bool)
	Neighbors(u int) []int

	// Utilities
	Print()
}
