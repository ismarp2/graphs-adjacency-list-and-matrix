package main

import (
    "errors"
    "flag"
    "fmt"
    "log"
    "math"
    "os"
    "strings"

    "grafos_t1/models"
)

func main() {
    rep := flag.String("rep", "list", "graph representation: list|matrix")
    file := flag.String("file", "", "path to graph file (format: V A D P then A lines of edges)")
    algo := flag.String("algo", "bfs", "algorithm: bfs|dfs|dijkstra")
    src := flag.Int("src", 0, "source vertex index")
    tgt := flag.Int("tgt", -1, "target vertex (optional, used to print path in dijkstra)")
    flag.Parse()

    if strings.TrimSpace(*file) == "" {
        usageErr(errors.New("missing -file"))
    }

    g, err := models.LoadFromFile(*file, *rep)
    if err != nil {
        log.Fatalf("erro ao carregar grafo: %v", err)
    }

    switch strings.ToLower(*algo) {
    case "bfs":
        order := models.BFS(g, *src)
        fmt.Printf("BFS a partir de %d: %v\n", *src, order)
    case "dfs":
        order := models.DFS(g, *src)
        fmt.Printf("DFS a partir de %d: %v\n", *src, order)
    case "dijkstra":
        dist, parent := models.Dijkstra(g, *src)
        fmt.Printf("Dijkstra a partir de %d\n", *src)
        for v, d := range dist {
            if math.IsInf(d, 1) {
                fmt.Printf("dist(%d) = inf\n", v)
            } else {
                fmt.Printf("dist(%d) = %.2f\n", v, d)
            }
        }
        if *tgt >= 0 && *tgt < g.VertexCount() {
            path := models.ReconstructPath(parent, *tgt)
            fmt.Printf("caminho %d->%d: %v\n", *src, *tgt, path)
        }
    default:
        usageErr(fmt.Errorf("algoritmo desconhecido: %s", *algo))
    }
}

func usageErr(err error) {
    fmt.Fprintf(os.Stderr, "Erro: %v\n", err)
    fmt.Fprintf(os.Stderr, "Uso: go run . -rep [list|matrix] -file caminho -algo [bfs|dfs|dijkstra] -src N [-tgt M]\n")
    os.Exit(2)
}
