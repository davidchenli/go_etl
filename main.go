package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type Result struct {
	Index      int     `json:"index"`
	Status     int     `json:"status"`
	DurationMS float64 `json:"duration_ms"`
	Err        string  `json:"err,omitempty"`
	Time       string  `json:"time"`
}

type Summary struct {
	TotalRequests int     `json:"total_requests"`
	SuccessCount  int64   `json:"success_count"`
	FailureCount  int64   `json:"failure_count"`
	AvgMS         float64 `json:"avg_ms"`
	P95MS         float64 `json:"p95_ms"`
	TotalTimeSec  float64 `json:"total_time_sec"`
	RunAt         string  `json:"run_at"`
}

func logJSON(v interface{}, detail bool) {
	b, _ := json.Marshal(v)
	if detail {
		fmt.Println(string(b))
	}
}

func worker(id int, jobs <-chan int, results chan<- float64, client *http.Client, domain string, detail bool, success, failure *int64, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := range jobs {
		reqStart := time.Now()
		reqCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		req, err := http.NewRequestWithContext(reqCtx, "GET", domain, nil)
		if err != nil {
			atomic.AddInt64(failure, 1)
			res := Result{
				Index:      i,
				Status:     0,
				DurationMS: float64(time.Since(reqStart).Milliseconds()),
				Err:        err.Error(),
				Time:       time.Now().Format(time.RFC3339Nano),
			}
			logJSON(res, detail)
			cancel()
			continue
		}

		resp, err := client.Do(req)
		duration := time.Since(reqStart).Seconds() * 1000.0
		if err != nil {
			atomic.AddInt64(failure, 1)
			res := Result{
				Index:      i,
				Status:     0,
				DurationMS: duration,
				Err:        err.Error(),
				Time:       time.Now().Format(time.RFC3339Nano),
			}
			logJSON(res, detail)
			results <- duration
			cancel()
			continue
		}

		_ = resp.Body.Close()

		if resp.StatusCode == 200 {
			atomic.AddInt64(success, 1)
		} else {
			atomic.AddInt64(failure, 1)
		}

		res := Result{
			Index:      i,
			Status:     resp.StatusCode,
			DurationMS: duration,
			Time:       time.Now().Format(time.RFC3339Nano),
		}
		logJSON(res, detail)
		results <- duration
		cancel()
	}
}

func main() {
	domainFlag := flag.String("domain", "", "target domain or URL (e.g. https://example.com/path). If empty, checks ENV DOMAIN")
	totalFlag := flag.Int("n", 10000, "number of requests")
	concurrencyFlag := flag.Int("c", 5, "number of concurrent workers")
	printFlag := flag.Bool("d", false, "whether print detail request")
	flag.Parse()

	domain := *domainFlag
	if domain == "" {
		log.Fatalf("domain not specified. use -domain")
	}

	n := *totalFlag
	concurrency := *concurrencyFlag
	detail := *printFlag

	tr := &http.Transport{
		DisableKeepAlives: true,
	}
	client := &http.Client{
		Transport: tr,
		Timeout:   10 * time.Second,
	}

	var success int64
	var failure int64

	startAll := time.Now()

	logJSON(map[string]interface{}{
		"msg":        "start_test",
		"domain":     domain,
		"requests":   n,
		"concurrent": concurrency,
		"start_time": startAll.Format(time.RFC3339Nano),
	}, true)

	jobs := make(chan int, n)
	results := make(chan float64, n)

	var wg sync.WaitGroup
	for w := 0; w < concurrency; w++ {
		wg.Add(1)
		go worker(w, jobs, results, client, domain, detail, &success, &failure, &wg)
	}

	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	durations := make([]float64, 0, n)
	for d := range results {
		durations = append(durations, d)
	}

	totalDur := time.Since(startAll).Seconds()
	var avg, p95 float64
	if len(durations) > 0 {
		sum := 0.0
		for _, d := range durations {
			sum += d
		}
		avg = sum / float64(len(durations))
		sort.Float64s(durations)
		idx := int(float64(len(durations))*0.95) - 1
		if idx < 0 {
			idx = 0
		}
		if idx >= len(durations) {
			idx = len(durations) - 1
		}
		p95 = durations[idx]
	}

	finishAll := time.Now()
	summary := Summary{
		TotalRequests: n,
		SuccessCount:  success,
		FailureCount:  failure,
		AvgMS:         avg,
		P95MS:         p95,
		TotalTimeSec:  totalDur,
		RunAt:         finishAll.Format(time.RFC3339Nano),
	}
	logJSON(map[string]interface{}{
		"msg":           "finished",
		"finished_time": finishAll.Format(time.RFC3339Nano),
		"summary":       summary,
	}, true)

	fmt.Printf("\nRESULT: total=%d success=%d failure=%d avg_ms=%.3f p95_ms=%.3f total_time_s=%.3f\n",
		summary.TotalRequests, summary.SuccessCount, summary.FailureCount, summary.AvgMS, summary.P95MS, summary.TotalTimeSec)
}
