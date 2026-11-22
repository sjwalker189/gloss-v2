// Copyright 2026 The Gloss Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Gcbench runs one GC workload and prints the collector's numbers. It is
// the Go 1.27 baseline for the Odin compiler's GC parity gate; gcbench.gl
// is the same program in Gloss. Run with stock Go:
//
//	go run . -w binarytrees|jsonservice|liveheap
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"math"
	"runtime"
	"runtime/metrics"
	"sync"
	"time"
)

var sink any

// binarytrees: the Benchmarks Game program at depth 21. Many short-lived
// small objects, a small live heap.

type node struct{ left, right *node }

func bottomUp(d int) *node {
	if d <= 0 {
		return &node{}
	}
	return &node{bottomUp(d - 1), bottomUp(d - 1)}
}

func (n *node) check() int {
	if n.left == nil {
		return 1
	}
	return 1 + n.left.check() + n.right.check()
}

func binaryTrees() {
	const maxDepth = 21
	sink = bottomUp(maxDepth + 1).check()
	long := bottomUp(maxDepth)
	var wg sync.WaitGroup
	for d := 4; d <= maxDepth; d += 2 {
		wg.Add(1)
		go func(d int) {
			defer wg.Done()
			iters := 1 << (maxDepth - d + 4)
			c := 0
			for range iters {
				c += bottomUp(d).check()
			}
			sink = c
		}(d)
	}
	wg.Wait()
	sink = long.check()
}

// jsonservice: request handlers that build a record, encode and decode it,
// and keep the latest 100k decoded records in a shared cache.

type item struct {
	SKU   string            `json:"sku"`
	Qty   int               `json:"qty"`
	Price float64           `json:"price"`
	Tags  []string          `json:"tags"`
	Attrs map[string]string `json:"attrs"`
}

type order struct {
	ID       int     `json:"id"`
	Customer string  `json:"customer"`
	Items    []item  `json:"items"`
	Notes    string  `json:"notes"`
	Total    float64 `json:"total"`
}

func makeOrder(id int) order {
	o := order{ID: id, Customer: fmt.Sprintf("customer-%d", id%5000), Notes: "deliver to the back door, ring twice"}
	for i := range 2 + id%6 {
		it := item{
			SKU:   fmt.Sprintf("sku-%d-%d", id%977, i),
			Qty:   1 + i,
			Price: float64(id%1000) / 7,
			Tags:  []string{"a", "bb", fmt.Sprint(i)},
			Attrs: map[string]string{"color": "red", "size": fmt.Sprint(i)},
		}
		o.Items = append(o.Items, it)
		o.Total += it.Price * float64(it.Qty)
	}
	return o
}

func jsonService() {
	const requests = 2_000_000
	const cacheSize = 100_000
	cache := make([]*order, cacheSize)
	var mu sync.Mutex
	workers := runtime.GOMAXPROCS(0)
	var wg sync.WaitGroup
	for w := range workers {
		wg.Add(1)
		go func(w int) {
			defer wg.Done()
			for id := w; id < requests; id += workers {
				b, err := json.Marshal(makeOrder(id))
				if err != nil {
					panic(err)
				}
				o := new(order)
				if err := json.Unmarshal(b, o); err != nil {
					panic(err)
				}
				mu.Lock()
				cache[id%cacheSize] = o
				mu.Unlock()
			}
		}(w)
	}
	wg.Wait()
	sink = cache
}

// liveheap: a 1 GB live heap of pointer-linked records, then churn that
// allocates short-lived garbage and rewires part of the live heap.

type rec struct {
	next, other *rec
	key         int
	payload     [64]byte
}

func liveHeap() {
	const live = 8_000_000 // about 1 GB with the index
	recs := make([]*rec, live)
	for i := range recs {
		recs[i] = &rec{key: i}
		if i > 0 {
			recs[i].next = recs[i-1]
		}
	}
	index := make(map[int]*rec, live/8)
	for i := 0; i < live; i += 8 {
		index[i] = recs[i]
	}
	x := uint64(88172645463325252)
	for round := range 40_000_000 {
		x ^= x << 13
		x ^= x >> 7
		x ^= x << 17
		g := make([]byte, 16+int(x%240))
		sink = g
		if round%16 == 0 {
			a, b := recs[x%live], recs[(x>>20)%live]
			a.other = b
			if round%1024 == 0 {
				recs[x%live] = &rec{key: int(x), next: a}
			}
		}
	}
	sink = index
	runtime.KeepAlive(recs)
}

// The measurement: runtime/metrics before and after, and a sampler for
// peak values.

var names = []string{
	"/gc/heap/allocs:bytes",
	"/gc/cycles/total:gc-cycles",
	"/cpu/classes/gc/total:cpu-seconds",
	"/cpu/classes/total:cpu-seconds",
	"/sched/pauses/total/gc:seconds",
	"/memory/classes/heap/objects:bytes",
	"/gc/heap/live:bytes",
	"/memory/classes/total:bytes",
}

func read() []metrics.Sample {
	s := make([]metrics.Sample, len(names))
	for i, n := range names {
		s[i].Name = n
	}
	metrics.Read(s)
	return s
}

// quantile returns the upper bound of the bucket holding quantile q.
func quantile(h *metrics.Float64Histogram, q float64) float64 {
	var total uint64
	for _, c := range h.Counts {
		total += c
	}
	if total == 0 {
		return 0
	}
	want := uint64(math.Ceil(q * float64(total)))
	var seen uint64
	for i, c := range h.Counts {
		seen += c
		if seen >= want {
			return h.Buckets[i+1]
		}
	}
	return h.Buckets[len(h.Buckets)-1]
}

func maxBucket(h *metrics.Float64Histogram) float64 {
	for i := len(h.Counts) - 1; i >= 0; i-- {
		if h.Counts[i] > 0 {
			return h.Buckets[i+1]
		}
	}
	return 0
}

func main() {
	w := flag.String("w", "binarytrees", "workload: binarytrees, jsonservice or liveheap")
	flag.Parse()
	work := map[string]func(){"binarytrees": binaryTrees, "jsonservice": jsonService, "liveheap": liveHeap}[*w]
	if work == nil {
		panic("unknown workload " + *w)
	}

	var peakHeap, peakLive, peakTotal uint64
	done := make(chan struct{})
	sampled := make(chan struct{})
	go func() {
		defer close(sampled)
		t := time.NewTicker(time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				s := read()
				peakHeap = max(peakHeap, s[5].Value.Uint64())
				peakLive = max(peakLive, s[6].Value.Uint64())
				peakTotal = max(peakTotal, s[7].Value.Uint64())
			}
		}
	}()

	before := read()
	start := time.Now()
	work()
	wall := time.Since(start)
	after := read()
	close(done)
	<-sampled

	allocs := after[0].Value.Uint64() - before[0].Value.Uint64()
	cycles := after[1].Value.Uint64() - before[1].Value.Uint64()
	gcCPU := after[2].Value.Float64() - before[2].Value.Float64()
	allCPU := after[3].Value.Float64() - before[3].Value.Float64()
	h := after[4].Value.Float64Histogram()
	ms := func(s float64) string { return fmt.Sprintf("%.3f ms", s*1e3) }
	fmt.Printf("workload       %s (Go %s, GOMAXPROCS %d, GOGC default)\n", *w, runtime.Version(), runtime.GOMAXPROCS(0))
	fmt.Printf("wall           %.2f s\n", wall.Seconds())
	fmt.Printf("allocated      %.1f MB (%.0f MB/s)\n", float64(allocs)/1e6, float64(allocs)/1e6/wall.Seconds())
	fmt.Printf("gc cycles      %d\n", cycles)
	fmt.Printf("gc cpu         %.1f%% of %.1f cpu-s\n", 100*gcCPU/allCPU, allCPU)
	fmt.Printf("pause p50      %s\n", ms(quantile(h, 0.50)))
	fmt.Printf("pause p99      %s\n", ms(quantile(h, 0.99)))
	fmt.Printf("pause max      %s\n", ms(maxBucket(h)))
	fmt.Printf("peak heap      %.1f MB (objects)\n", float64(peakHeap)/1e6)
	fmt.Printf("peak live      %.1f MB (marked live after a cycle)\n", float64(peakLive)/1e6)
	fmt.Printf("peak/live      %.2f\n", float64(peakHeap)/float64(max(peakLive, 1)))
	fmt.Printf("peak memory    %.1f MB (all runtime memory)\n", float64(peakTotal)/1e6)
}
