package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/emirpasic/gods/queues/priorityqueue"
)

func main() {
	fs := NewFastScanner(os.Stdin)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	N, M, Y := fs.NextInt(), fs.NextInt(), fs.NextInt()
	P_LIST := make([]int, 8)
	for i := range P_LIST {
		P_LIST[i] = fs.NextInt()
	}

	graph := make([][]Edge, N)
	for i := 0; i < M; i++ {
		U, V, C := fs.NextInt()-1, fs.NextInt()-1, fs.NextInt()-1
		colorBit := 1 << C
		graph[U] = append(graph[U], Edge{to: V, colorBit: colorBit})
		graph[V] = append(graph[V], Edge{to: U, colorBit: colorBit})
	}

	best := N
	for mask := 0; mask < 1<<8; mask++ {
		cost := 0
		for color, price := range P_LIST {
			if mask&(1<<color) != 0 {
				cost += price
			}
		}
		if cost <= Y {
			best = min(best, Dijkstra(graph, mask))
		}
	}

	if best == N {
		best = -1
	}
	fmt.Fprintln(out, best)
}

type Edge struct {
	to       int
	colorBit int
}

type QueueEntry struct {
	vertex   int
	distance int
}

func Dijkstra(graph [][]Edge, mask int) int {
	n := len(graph)
	distances := make([]int, n)
	for i := range distances {
		distances[i] = n
	}
	distances[0] = 0

	queue := priorityqueue.NewWith(func(a, b interface{}) int {
		return a.(QueueEntry).distance - b.(QueueEntry).distance
	})
	queue.Enqueue(QueueEntry{vertex: 0, distance: 0})
	for !queue.Empty() {
		value, _ := queue.Dequeue()
		current := value.(QueueEntry)
		if current.distance != distances[current.vertex] {
			continue
		}
		if current.vertex == n-1 {
			return current.distance
		}

		nextDistance := current.distance + 1
		for _, edge := range graph[current.vertex] {
			if mask&edge.colorBit == 0 || nextDistance >= distances[edge.to] {
				continue
			}
			distances[edge.to] = nextDistance
			queue.Enqueue(QueueEntry{vertex: edge.to, distance: nextDistance})
		}
	}
	return n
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
