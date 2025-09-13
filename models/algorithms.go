package models

import (
	"container/list"
	"math"
	"sort"
)

// BFS performs Breadth-First Search from source s, returning the visitation order.
func BFS(g Graph, s int) []int {
	n := g.VertexCount()
	if s < 0 || s >= n {
		return []int{}
	}
	visited := make([]bool, n)
	order := []int{}
	q := list.New()
	visited[s] = true
	q.PushBack(s)
	for q.Len() > 0 {
		u := q.Remove(q.Front()).(int)
		order = append(order, u)
		nbrs := g.Neighbors(u)
		sort.Ints(nbrs)
		for _, v := range nbrs {
			if !visited[v] {
				visited[v] = true
				q.PushBack(v)
			}
		}
	}
	return order
}

// DFS performs Depth-First Search from source s, returning the visitation order.
func DFS(g Graph, s int) []int {
	n := g.VertexCount()
	if s < 0 || s >= n {
		return []int{}
	}
	visited := make([]bool, n)
	order := []int{}
	var dfs func(u int)
	dfs = func(u int) {
		visited[u] = true
		order = append(order, u)
		nbrs := g.Neighbors(u)
		sort.Ints(nbrs)
		for _, v := range nbrs {
			if !visited[v] {
				dfs(v)
			}
		}
	}
	dfs(s)
	return order
}

// Dijkstra computes shortest paths from source s (for weighted graphs) and returns
// distances and parents arrays. For unweighted graphs, it still works treating weight 1.
func Dijkstra(g Graph, s int) ([]float64, []int) {
	n := g.VertexCount()
	dist := make([]float64, n)
	parent := make([]int, n)
	for i := 0; i < n; i++ {
		dist[i] = math.Inf(1)
		parent[i] = -1
	}
	if s < 0 || s >= n {
		return dist, parent
	}
	visited := make([]bool, n)
	dist[s] = 0
	for it := 0; it < n; it++ {
		// pick unvisited with smallest dist
		u := -1
		best := math.Inf(1)
		for i := 0; i < n; i++ {
			if !visited[i] && dist[i] < best {
				best = dist[i]
				u = i
			}
		}
		if u == -1 {
			break
		}
		visited[u] = true
		nbrs := g.Neighbors(u)
		for _, v := range nbrs {
			w, _ := g.EdgeWeight(u, v)
			alt := dist[u] + w
			if alt < dist[v] {
				dist[v] = alt
				parent[v] = u
			}
		}
	}
	return dist, parent
}

// ReconstructPath builds the path from s to t using the parents array returned by Dijkstra.
func ReconstructPath(parent []int, t int) []int {
	path := []int{}
	for t != -1 {
		path = append(path, t)
		t = parent[t]
	}
	// reverse
	for i, j := 0, len(path)-1; i < j; i, j = i+1, j-1 {
		path[i], path[j] = path[j], path[i]
	}
	return path
}
