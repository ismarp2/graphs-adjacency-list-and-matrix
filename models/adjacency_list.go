package models

import (
	"errors"
	"fmt"
	"math"
)

type GraphList struct {
	labels   []string
	adj      []map[int]float64 // neighbor -> weight (1.0 for unweighted)
	directed bool
	weighted bool
}

func NewGraphList(directed, weighted bool) *GraphList {
	return &GraphList{
		labels:   []string{},
		adj:      []map[int]float64{},
		directed: directed,
		weighted: weighted,
	}
}

func (g *GraphList) VertexCount() int { return len(g.labels) }
func (g *GraphList) IsDirected() bool { return g.directed }
func (g *GraphList) IsWeighted() bool { return g.weighted }

func (g *GraphList) InsertVertex(label string) bool {
	g.labels = append(g.labels, label)
	g.adj = append(g.adj, map[int]float64{})
	return true
}

func (g *GraphList) RemoveVertex(index int) bool {
	n := len(g.labels)
	if index < 0 || index >= n {
		return false
	}
	// remove index from labels and adjacency list
	g.labels = append(g.labels[:index], g.labels[index+1:]...)
	g.adj = append(g.adj[:index], g.adj[index+1:]...)
	// fix references greater than index
	for u := range g.adj {
		for v := range g.adj[u] {
			if v == index {
				delete(g.adj[u], v)
			} else if v > index {
				w := g.adj[u][v]
				delete(g.adj[u], v)
				g.adj[u][v-1] = w
			}
		}
	}
	return true
}

func (g *GraphList) LabelOf(index int) (string, error) {
	if index < 0 || index >= len(g.labels) {
		return "", errors.New("indice de vertice invalido")
	}
	return g.labels[index], nil
}

func (g *GraphList) InsertEdge(u, v int, weight float64) bool {
	n := len(g.labels)
	if u < 0 || v < 0 || u >= n || v >= n {
		return false
	}
	w := 1.0
	if g.weighted {
		w = weight
	}
	if g.adj[u] == nil {
		g.adj[u] = map[int]float64{}
	}
	g.adj[u][v] = w
	if !g.directed {
		if g.adj[v] == nil {
			g.adj[v] = map[int]float64{}
		}
		g.adj[v][u] = w
	}
	return true
}

func (g *GraphList) RemoveEdge(u, v int) bool {
	n := len(g.labels)
	if u < 0 || v < 0 || u >= n || v >= n {
		return false
	}
	if g.adj[u] != nil {
		delete(g.adj[u], v)
	}
	if !g.directed && g.adj[v] != nil {
		delete(g.adj[v], u)
	}
	return true
}

func (g *GraphList) ExistsEdge(u, v int) bool {
	n := len(g.labels)
	if u < 0 || v < 0 || u >= n || v >= n {
		return false
	}
	_, ok := g.adj[u][v]
	return ok
}

func (g *GraphList) EdgeWeight(u, v int) (float64, bool) {
	if !g.ExistsEdge(u, v) {
		return math.Inf(1), false
	}
	return g.adj[u][v], true
}

func (g *GraphList) Neighbors(u int) []int {
	res := []int{}
	n := len(g.labels)
	if u < 0 || u >= n {
		return res
	}
	for v := range g.adj[u] {
		res = append(res, v)
	}
	return res
}

func (g *GraphList) Print() {
	fmt.Printf("Grafo (Lista) - directed=%v weighted=%v\n", g.directed, g.weighted)
	fmt.Printf("Vertices (%d): ", len(g.labels))
	for i, l := range g.labels {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%d:%s", i, l)
	}
	fmt.Println()
	for u := range g.adj {
		fmt.Printf("%d:", u)
		first := true
		for v, w := range g.adj[u] {
			if !first {
				fmt.Print(",")
			}
			first = false
			if g.weighted {
				fmt.Printf(" %d(%.2f)", v, w)
			} else {
				fmt.Printf(" %d", v)
			}
		}
		fmt.Println()
	}
}
