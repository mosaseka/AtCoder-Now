package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	// "github.com/emirpasic/gods/queues/priorityqueue"
)

type Graph struct {
	edges [][]int
}

func NewGraph(nodes int) *Graph {
	return &Graph{edges: make([][]int, nodes)}
}

func (g *Graph) AddEdge(u, v int) {
	g.edges[u] = append(g.edges[u], v)
	g.edges[v] = append(g.edges[v], u)
}

func BFS(graph *Graph, start, goal int) int {
	dist := make([]int, len(graph.edges))
	queue := []int{start}
	dist[start] = 1

	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if node == goal {
			return dist[node]
		}
		for _, next := range graph.edges[node] {
			if dist[next] == 0 {
				dist[next] = dist[node] + 1
				queue = append(queue, next)
			}
		}
	}
	return -1
}

func main() {
	fs := NewFastScanner(os.Stdin)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	N := fs.NextInt()
	A_LIST := make([][]int, N)
	for row := range A_LIST {
		A_LIST[row] = make([]int, N)
		for col := range A_LIST[row] {
			A_LIST[row][col] = fs.NextInt()
		}
	}

	graph := NewGraph(N * N)
	directions := [][2]int{{0, 1}, {1, 0}}
	for row := range A_LIST {
		for col, current := range A_LIST[row] {
			for _, direction := range directions {
				nextRow, nextCol := row+direction[0], col+direction[1]
				if nextRow >= N || nextCol >= N {
					continue
				}
				even, odd := current, A_LIST[nextRow][nextCol]
				if (row+col)%2 != 0 {
					even, odd = odd, even
				}
				if even > odd {
					graph.AddEdge(row*N+col, nextRow*N+nextCol)
				}
			}
		}
	}
	fmt.Fprintln(out, BFS(graph, 0, N*N-1))
}

type FastScanner struct {
	in     io.Reader
	buffer []byte
	ptr    int
	buflen int
}

func NewFastScanner(r io.Reader) *FastScanner {
	return &FastScanner{
		in:     r,
		buffer: make([]byte, 1<<16),
	}
}

func (fs *FastScanner) hasNextByte() bool {
	if fs.ptr < fs.buflen {
		return true
	}
	fs.ptr = 0
	n, err := fs.in.Read(fs.buffer)
	if err != nil {
		return false
	}
	fs.buflen = n
	return fs.buflen > 0
}

func (fs *FastScanner) readByte() int {
	if fs.hasNextByte() {
		b := fs.buffer[fs.ptr]
		fs.ptr++
		return int(b)
	}
	return -1
}

func isPrintableChar(c int) bool {
	return 33 <= c && c <= 126
}

func (fs *FastScanner) HasNext() bool {
	for fs.hasNextByte() && !isPrintableChar(int(fs.buffer[fs.ptr])) {
		fs.ptr++
	}
	return fs.hasNextByte()
}

func (fs *FastScanner) Next() string {
	if !fs.HasNext() {
		panic("NoSuchElementException")
	}
	b := make([]byte, 0, 16)
	c := fs.readByte()
	for isPrintableChar(c) {
		b = append(b, byte(c))
		c = fs.readByte()
	}
	return string(b)
}

func (fs *FastScanner) NextInt64() int64 {
	if !fs.HasNext() {
		panic("NoSuchElementException")
	}

	var n int64 = 0
	minus := false

	b := fs.readByte()
	if b == '-' {
		minus = true
		b = fs.readByte()
	}
	if b < '0' || '9' < b {
		panic("NumberFormatException")
	}

	for {
		if '0' <= b && b <= '9' {
			n = n*10 + int64(b-'0')
		} else if b == -1 || !isPrintableChar(b) {
			if minus {
				return -n
			}
			return n
		} else {
			panic("NumberFormatException")
		}
		b = fs.readByte()
	}
}

func (fs *FastScanner) NextInt() int {
	x := fs.NextInt64()
	if x < -2147483648 || x > 2147483647 {
		panic("NumberFormatException")
	}
	return int(x)
}

func (fs *FastScanner) NextFloat64() float64 {
	s := fs.Next()
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		panic("NumberFormatException")
	}
	return v
}
