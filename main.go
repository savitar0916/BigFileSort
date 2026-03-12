package main

import (
	"bufio"
	"container/heap"
	"flag"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"time"
)

func main() {
	n := flag.Int64("n", 1000000, "how many random numbers to generate")
	chunkSize := flag.Int("chunk", 2000000, "numbers per chunk")
	flag.Parse()

	fmt.Println("Generating data...")
	generate("input.txt", *n)

	fmt.Println("Splitting & sorting chunks...")
	chunks := splitAndSort("input.txt", *chunkSize)

	fmt.Println("Merging...")
	merge(chunks, "sorted.txt")

	fmt.Println("Done")
}

func generate(path string, n int64) {
	f, _ := os.Create(path)
	defer f.Close()

	w := bufio.NewWriter(f)
	rand.Seed(time.Now().UnixNano())

	for i := int64(0); i < n; i++ {
		fmt.Fprintln(w, rand.Int63())
	}
	w.Flush()
}

func splitAndSort(path string, chunkSize int) []string {
	f, _ := os.Open(path)
	defer f.Close()

	sc := bufio.NewScanner(f)
	nums := make([]int64, 0, chunkSize)
	var files []string
	id := 0

	flush := func() {
		sort.Slice(nums, func(i, j int) bool { return nums[i] < nums[j] })
		name := fmt.Sprintf("chunk_%d.txt", id)
		id++

		out, _ := os.Create(name)
		w := bufio.NewWriter(out)
		for _, n := range nums {
			fmt.Fprintln(w, n)
		}
		w.Flush()
		out.Close()
		files = append(files, name)
		nums = nums[:0]
	}

	for sc.Scan() {
		v, _ := strconv.ParseInt(sc.Text(), 10, 64)
		nums = append(nums, v)
		if len(nums) == chunkSize {
			flush()
		}
	}
	if len(nums) > 0 {
		flush()
	}
	return files
}

type Item struct {
	val int64
	idx int
}
type MinHeap []Item

func (h MinHeap) Len() int            { return len(h) }
func (h MinHeap) Less(i, j int) bool  { return h[i].val < h[j].val }
func (h MinHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *MinHeap) Push(x interface{}) { *h = append(*h, x.(Item)) }
func (h *MinHeap) Pop() interface{} {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
}

func merge(files []string, out string) {
	readers := make([]*bufio.Scanner, len(files))
	open := make([]*os.File, len(files))

	for i, f := range files {
		open[i], _ = os.Open(f)
		readers[i] = bufio.NewScanner(open[i])
	}

	outFile, _ := os.Create(out)
	defer outFile.Close()
	w := bufio.NewWriter(outFile)

	h := &MinHeap{}
	heap.Init(h)

	for i, sc := range readers {
		if sc.Scan() {
			v, _ := strconv.ParseInt(sc.Text(), 10, 64)
			heap.Push(h, Item{v, i})
		}
	}

	for h.Len() > 0 {
		it := heap.Pop(h).(Item)
		fmt.Fprintln(w, it.val)

		if readers[it.idx].Scan() {
			v, _ := strconv.ParseInt(readers[it.idx].Text(), 10, 64)
			heap.Push(h, Item{v, it.idx})
		}
	}

	w.Flush()
	for _, f := range open {
		f.Close()
	}
}
