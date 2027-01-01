package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"
)

func main() {
	const workers = 200
	c := http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{MaxIdleConns: workers, MaxIdleConnsPerHost: workers}}
	urls := make([]string, 300)
	refs := make([][]byte, 300)
	hash := sha256.New()
	fetch := func(k int) []byte {
		r, e := c.Get(urls[k])
		if e != nil {
			panic(e)
		}
		b, e := io.ReadAll(r.Body)
		r.Body.Close()
		if e != nil || r.StatusCode != 200 {
			panic("request failed")
		}
		return b
	}
	for i := range urls {
		p := fmt.Sprintf("item%03d", i)
		urls[i] = "http://127.0.0.1:" + os.Args[1] + "/api/suggest?q=" + p
		refs[i] = fetch(i)
		var a []struct {
			Query string
			Score float64
		}
		if json.Unmarshal(refs[i], &a) != nil || len(a) != 10 {
			panic("bad list")
		}
		for j, v := range a {
			if !strings.HasPrefix(v.Query, p) || (j > 0 && a[j-1].Score < v.Score) {
				panic("bad result")
			}
		}
		hash.Write(refs[i])
	}
	fmt.Printf("port=%s sha256=%x\n", os.Args[1], hash.Sum(nil))
	for _, n := range []int{30000, 150000} {
		ts := make([]int64, n)
		var wg sync.WaitGroup
		start := time.Now()
		for j := 0; j < workers; j++ {
			wg.Add(1)
			go func(j int) {
				defer wg.Done()
				for i := j; i < n; i += workers {
					k := (j*73 + (i/workers)*137) % 300
					t := time.Now()
					b := fetch(k)
					ts[i] = time.Since(t).Microseconds()
					if !bytes.Equal(b, refs[k]) {
						panic("mismatch")
					}
				}
			}(j)
		}
		wg.Wait()
		secs := time.Since(start).Seconds()
		sort.Slice(ts, func(i, j int) bool { return ts[i] < ts[j] })
		fmt.Printf("n=%d rps=%.1f p50=%d p95=%d p99=%d us\n", n, float64(n)/secs, ts[n/2-1], ts[n*95/100-1], ts[n*99/100-1])
	}
}
