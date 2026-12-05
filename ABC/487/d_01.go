package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	// "github.com/emirpasic/gods/queues/priorityqueue"
)

type Cell struct {
	row, col int
}

func (p Cell) less(q Cell) bool {
	return p.row < q.row || (p.row == q.row && p.col < q.col)
}

func main() {
	fs := NewFastScanner(os.Stdin)
	out := bufio.NewWriterSize(os.Stdout, 1<<20)
	defer out.Flush()

	N, M := fs.NextInt(), fs.NextInt()
	S_LIST := make([]Cell, N)
	var S_Min, S_Max Cell
	for i := range S_LIST {
		cell := Cell{fs.NextInt(), fs.NextInt()}
		S_LIST[i] = cell
		if i == 0 || cell.less(S_Min) {
			S_Min = cell
		}
		if i == 0 || S_Max.less(cell) {
			S_Max = cell
		}
	}

	T_LIST := make(map[Cell]bool, M)
	var T_Min, T_Max Cell
	for i := 0; i < M; i++ {
		cell := Cell{fs.NextInt(), fs.NextInt()}
		T_LIST[cell] = false
		if i == 0 || cell.less(T_Min) {
			T_Min = cell
		}
		if i == 0 || T_Max.less(cell) {
			T_Max = cell
		}
	}

	first := Cell{T_Min.row - S_Min.row, T_Min.col - S_Min.col}
	second := Cell{T_Max.row - S_Max.row, T_Max.col - S_Max.col}
	shifts := []Cell{first}
	if second != first {
		shifts = append(shifts, second)
	}

	remain := M
	for _, shift := range shifts {
		for _, cell := range S_LIST {
			goal := Cell{cell.row + shift.row, cell.col + shift.col}
			painted, exists := T_LIST[goal]
			if !exists {
				fmt.Fprintln(out, -1)
				return
			}
			if !painted {
				T_LIST[goal] = true
				remain--
			}
		}
	}
	if remain != 0 {
		fmt.Fprintln(out, -1)
		return
	}

	fmt.Fprintln(out, len(shifts))
	for _, shift := range shifts {
		fmt.Fprintln(out, shift.row, shift.col)
	}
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
