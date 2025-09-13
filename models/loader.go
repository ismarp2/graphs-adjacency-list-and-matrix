package models

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// LoadFromFile reads a graph from a text file with format:
// V A D P
// Ao Ad [Ap]
// ... A lines of edges
// D: 0 undirected, 1 directed
// P: 0 unweighted, 1 weighted
// The function returns a Graph using the desired representation ("list" or "matrix").
func LoadFromFile(path string, representation string) (Graph, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	scanner.Split(bufio.ScanLines)

	// Read header line
	if !scanner.Scan() {
		return nil, errors.New("arquivo vazio")
	}
	head := strings.Fields(strings.TrimSpace(scanner.Text()))
	if len(head) < 4 {
		return nil, fmt.Errorf("cabecalho invalido, esperado 4 valores e obteve %d", len(head))
	}
	V, err := strconv.Atoi(head[0])
	if err != nil { return nil, fmt.Errorf("V invalido: %v", err) }
	A, err := strconv.Atoi(head[1])
	if err != nil { return nil, fmt.Errorf("A invalido: %v", err) }
	D, err := strconv.Atoi(head[2])
	if err != nil || (D != 0 && D != 1) { return nil, fmt.Errorf("D invalido: %v", err) }
	P, err := strconv.Atoi(head[3])
	if err != nil || (P != 0 && P != 1) { return nil, fmt.Errorf("P invalido: %v", err) }

	directed := D == 1
	weighted := P == 1

	var g Graph
	switch strings.ToLower(representation) {
	case "list", "lista":
		g = NewGraphList(directed, weighted)
	case "matrix", "matriz":
		g = NewGraphMatrix(directed, weighted)
	default:
		return nil, fmt.Errorf("representacao desconhecida: %s", representation)
	}

	// Insert vertices with default labels as indices (string)
	for i := 0; i < V; i++ {
		g.InsertVertex(strconv.Itoa(i))
	}

    // Read A edges
    lineNum := 1
    readEdges := 0
    for readEdges < A {
        if !scanner.Scan() {
            return nil, fmt.Errorf("faltaram arestas: esperadas %d", A)
        }
        lineNum++
        line := strings.TrimSpace(scanner.Text())
        if line == "" { // ignore blank lines
            continue
        }
        fields := strings.Fields(line)
        if (!weighted && len(fields) != 2) || (weighted && len(fields) != 3) {
            return nil, fmt.Errorf("linha %d: formato de aresta invalido", lineNum)
        }
        u, err := strconv.Atoi(fields[0])
        if err != nil { return nil, fmt.Errorf("linha %d: origem invalida", lineNum) }
        v, err := strconv.Atoi(fields[1])
        if err != nil { return nil, fmt.Errorf("linha %d: destino invalido", lineNum) }
        w := 1.0
        if weighted {
            val, err := strconv.ParseFloat(fields[2], 64)
            if err != nil { return nil, fmt.Errorf("linha %d: peso invalido", lineNum) }
            w = val
        }
        if !g.InsertEdge(u, v, w) {
            return nil, fmt.Errorf("linha %d: falha ao inserir aresta %d->%d", lineNum, u, v)
        }
        readEdges++
    }

	return g, nil
}
