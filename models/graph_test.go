package models

import "testing"

func TestGraphMatrixBasicOps(t *testing.T) {
	g := NewGraphMatrix(false, false)
	g.InsertVertex("A")
	g.InsertVertex("B")
	g.InsertVertex("C")
	if g.VertexCount() != 3 { t.Fatalf("expected 3 vertices") }
	if !g.InsertEdge(0,1,1) || !g.InsertEdge(1,2,1) { t.Fatalf("insert edge failed") }
	if !g.ExistsEdge(0,1) || !g.ExistsEdge(1,0) { t.Fatalf("undirected edges should exist both ways") }
	if len(g.Neighbors(1)) == 0 { t.Fatalf("neighbors should not be empty") }
	g.RemoveEdge(1,2)
	if g.ExistsEdge(1,2) || g.ExistsEdge(2,1) { t.Fatalf("edge should be removed") }
	g.RemoveVertex(1) // removes B
	if g.VertexCount() != 2 { t.Fatalf("expected 2 vertices after removal") }
}

func TestGraphListBasicOps(t *testing.T) {
	g := NewGraphList(true, true)
	g.InsertVertex("A")
	g.InsertVertex("B")
	g.InsertVertex("C")
	if g.VertexCount() != 3 { t.Fatalf("expected 3 vertices") }
	if !g.InsertEdge(0,1,2.5) { t.Fatalf("insert edge failed") }
	if !g.ExistsEdge(0,1) { t.Fatalf("edge should exist") }
	if g.ExistsEdge(1,0) { t.Fatalf("directed: reverse edge should not exist") }
	if w, ok := g.EdgeWeight(0,1); !ok || w != 2.5 { t.Fatalf("expected weight 2.5") }
	g.RemoveVertex(0) // remove A, shifts indices
	if g.VertexCount() != 2 { t.Fatalf("expected 2 vertices after removal") }
}
