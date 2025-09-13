package models

import (
	"errors"
	"fmt"
	"math"
)

type GraphMatrix struct {
	labels   []string
	matrix   [][]float64 // 0 means no edge; >0 means edge with weight
	directed bool
	weighted bool
}

func NewGraphMatrix(directed, weighted bool) *GraphMatrix {
	return &GraphMatrix{
		labels:   []string{},
		matrix:   [][]float64{},
		directed: directed,
		weighted: weighted,
	}
}

func (g *GraphMatrix) VertexCount() int { return len(g.labels) }
func (g *GraphMatrix) IsDirected() bool { return g.directed }
func (g *GraphMatrix) IsWeighted() bool { return g.weighted }

func (g *GraphMatrix) InsertVertex(label string) bool {
	g.labels = append(g.labels, label)
	n := len(g.labels)
	// expand existing rows
	for i := range g.matrix {
		g.matrix[i] = append(g.matrix[i], 0)
	}
	// add new row
	row := make([]float64, n)
	g.matrix = append(g.matrix, row)
	return true
}

func (g *GraphMatrix) RemoveVertex(index int) bool {
	n := len(g.labels)
	if index < 0 || index >= n {
		return false
	}
	// remove row
	g.matrix = append(g.matrix[:index], g.matrix[index+1:]...)
	// remove column
	for i := range g.matrix {
		g.matrix[i] = append(g.matrix[i][:index], g.matrix[i][index+1:]...)
	}
	// remove label
	g.labels = append(g.labels[:index], g.labels[index+1:]...)
	return true
}

func (g *GraphMatrix) LabelOf(index int) (string, error) {
	if index < 0 || index >= len(g.labels) {
		return "", errors.New("indice de vertice invalido")
	}
	return g.labels[index], nil
}

func (g *GraphMatrix) InsertEdge(u, v int, weight float64) bool {
	n := len(g.labels)
	if u < 0 || v < 0 || u >= n || v >= n {
		return false
	}
	w := 1.0
	if g.weighted {
		w = weight
	}
	g.matrix[u][v] = w
	if !g.directed {
		g.matrix[v][u] = w
	}
	return true
}

func (g *GraphMatrix) RemoveEdge(u, v int) bool {
	n := len(g.labels)
	if u < 0 || v < 0 || u >= n || v >= n {
		return false
	}
	g.matrix[u][v] = 0
	if !g.directed {
		g.matrix[v][u] = 0
	}
	return true
}

func (g *GraphMatrix) ExistsEdge(u, v int) bool {
	n := len(g.labels)
	if u < 0 || v < 0 || u >= n || v >= n {
		return false
	}
	return g.matrix[u][v] != 0
}

func (g *GraphMatrix) EdgeWeight(u, v int) (float64, bool) {
	if !g.ExistsEdge(u, v) {
		return math.Inf(1), false
	}
	return g.matrix[u][v], true
}

func (g *GraphMatrix) Neighbors(u int) []int {
	res := []int{}
	n := len(g.labels)
	if u < 0 || u >= n {
		return res
	}
	for v := 0; v < n; v++ {
		if g.matrix[u][v] != 0 {
			res = append(res, v)
		}
	}
	return res
}

func (g *GraphMatrix) Print() {
	fmt.Printf("Grafo (Matriz) - directed=%v weighted=%v\n", g.directed, g.weighted)
	// print labels
	fmt.Printf("Vertices (%d): ", len(g.labels))
	for i, l := range g.labels {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%d:%s", i, l)
	}
	fmt.Println()
	// print adjacency matrix (no grid)
	for i := 0; i < len(g.labels); i++ {
		for j := 0; j < len(g.labels); j++ {
			val := g.matrix[i][j]
			if val == 0 {
				fmt.Print("0 ")
			} else {
				if g.weighted {
					fmt.Printf("%.2f ", val)
				} else {
					fmt.Print("1 ")
				}
			}
		}
		fmt.Println()
	}
}
