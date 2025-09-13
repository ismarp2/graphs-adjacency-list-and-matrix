# Graphs Project (M1 - Parts 1 and 2)

This project implements graph representations by adjacency List and Matrix, as well as basic operations, file reading, and the BFS, DFS, and Dijkstra algorithms, as specified in the instructions.

## Project Structure

- `models/graph.go` — Defines the base interface of `Graph`.
- `models/adjacency_list.go` — Implementation of `GraphList`.
- `models/adjacency_matrix.go` — Implementation of `GraphMatrix`.
- `models/loader.go` — Reads a graph from a file in the specified format (V A D P + edges).
- `models/algorithms.go` — BFS, DFS, and Dijkstra algorithms, and the `ReconstructPath` utility.
- `examples/` — Example graphs for quick testing.
- `main.go` — CLI to load a graph and run algorithms.

## Graph File Format

First line:
```
V A D P
```
- `V`: number of vertices
- `A`: number of edges (following lines)
- `D`: 0=Undirected, 1=Directed
- `P`: 0=Unweighted, 1=Weighted

Then, `A` lines of edges:
- If unweighted: `Ao Ad`
- If weighted: `Ao Ad Ap`

Notes:
- For undirected graphs (D=0), the edge is added in both directions.
- Vertex indices start at 0.

Example unweighted, undirected (`examples/graph_simple.txt`):
```
5 5 0 0
0 1
1 2
2 3
3 4
0 4
```

Example weighted and directed (`examples/graph_weighted_directed.txt`):
```
6 7 1 1
0 1 2.5
0 2 1.0
1 3 2.0
2 3 2.0
3 4 1.5
4 5 3.0
1 5 10.0
```

## Running

Run with adjacency list representation:
```
go run . -rep list -file examples/graph_simple.txt -algo bfs -src 0
```

Run with adjacency matrix representation:
```
go run . -rep matrix -file examples/graph_simple.txt -algo dfs -src 0
```

Run Dijkstra and reconstruct path to a target:
```
go run . -rep list -file examples/graph_weighted_directed.txt -algo dijkstra -src 0 -tgt 5
```

Parameters:
- `-rep`: `list` or `matrix`
- `-file`: path to the graph file
- `-algo`: `bfs`, `dfs`, or `dijkstra`
- `-src`: source vertex
- `-tgt`: (optional) target vertex to print path in Dijkstra

## Basic Operations Implemented
In both representations (list and matrix):
- Insert/remove vertex (`InsertVertex`, `RemoveVertex`)
- Vertex label (`LabelOf`)
- Insert/remove edge (`InsertEdge`, `RemoveEdge`)
- Edge existence (`ExistsEdge`)
- Edge weight (`EdgeWeight`)
- Neighbors (`Neighbors`)
- Print (`Print`)

## Tests

To run tests (if any):
```
go test ./...
```

## External Requirements

To read instructions/extractions, we used `pdftotext` (package `poppler`) to convert PDFs to text. This is not required to run the project.
