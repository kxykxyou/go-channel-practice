package main

import (
	"context"
	"fmt"
	"math/rand"
	"net/http"
	"sync"
	"time"
)

// 網路請求結果結構
type RequestResult struct {
	URL        string
	StatusCode int
	Duration   time.Duration
	Size       int64
	Error      error
}

// 批次請求統計
type BatchStats struct {
	Mu            *sync.Mutex
	requestUrls   []string
	TotalRequests int
	SuccessCount  int
	ErrorCount    int
	TotalSize     int64
	StartTime     time.Time
}

func (b BatchStats) TotalDuration() time.Duration {
	return time.Now().Sub(b.StartTime)
}

func (s *BatchStats) AddResult(result RequestResult) {
	s.Mu.Lock()
	defer s.Mu.Unlock()

	s.requestUrls = append(s.requestUrls, result.URL)
	s.TotalRequests++
	if result.Error == nil {
		s.SuccessCount++
		s.TotalSize += result.Size
	} else {
		s.ErrorCount++
	}
}

func main() {
	fmt.Println("=== 並發網路請求處理實戰 ===")

	// 測試 URL 列表
	urls := []string{
		"https://httpbin.org/delay/1",
		"https://httpbin.org/delay/2",
		"https://httpbin.org/status/200",
		"https://httpbin.org/status/404",
		"https://httpbin.org/status/500",
		"https://httpbin.org/json",
		"https://httpbin.org/xml",
		"https://httpbin.org/html",
		"https://httpbin.org/robots.txt",
		"https://httpbin.org/ip",
	}

	maxWorkers := 1000
	totalRequest := 100
	timeout := 100 * time.Second

	stats := &BatchStats{
		Mu:        &sync.Mutex{},
		StartTime: time.Now(),
	}

	// TODO: 步驟 1 - 創建 context 和 channels
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// TODO: 創建必要的 channels
	// urlChan: 傳遞待請求的 URL
	// resultChan: 傳遞請求結果
	// workerPool: 控制並發請求數量
	urlChan := make(chan string)
	resultChan := make(chan RequestResult)
	workerPool := make(chan struct{}, maxWorkers)
	doneChan := make(chan struct{})

	for i := 0; i < maxWorkers; i++ {
		workerPool <- struct{}{}
	}

	client := &http.Client{}

	// TODO: 步驟 2 - 啟動 URL 分發器
	go urlDispatcher(urls, urlChan, totalRequest)

	// TODO: 步驟 3 - 啟動 worker pool
	// 建議啟動 3 個 worker
	go requestWorker(ctx, urlChan, resultChan, workerPool, client)

	// TODO: 步驟 4 - 啟動結果收集器
	go resultCollector(resultChan, stats, doneChan)

	// TODO: 步驟 5 - 等待完成並顯示報告
	<-doneChan

	// printResultStats(stats)

	fmt.Println("網路請求處理完成！")
}

func printResultStats(stats *BatchStats) {
	fmt.Printf("")
}

// urlDispatcher 分發 URL 到 channel
func urlDispatcher(urls []string, urlChan chan<- string, totalRequest int) {
	defer close(urlChan)

	fmt.Println("📡 開始分發 URL...")

	// TODO: 實現 URL 分發邏輯
	// 1. 遍歷 URL 列表
	// 2. 發送每個 URL 到 channel
	for i := 0; i < totalRequest; i++ {
		urlChan <- randomUrl(urls)
	}
}

func randomUrl(urls []string) string {
	return urls[rand.Intn(len(urls))]
}

// requestWorker 處理網路請求
func requestWorker(
	ctx context.Context,
	urlChan <-chan string,
	resultChan chan<- RequestResult,
	workerPool chan struct{},
	client *http.Client,
) {
	wg := &sync.WaitGroup{}
	defer close(resultChan)
	defer wg.Wait()

	// TODO: 實現 worker 邏輯
	// 關鍵問題：何時取得/釋放 workerPool token？

	for {
		select {
		case <-ctx.Done():
			fmt.Println("cancel context超時!Graceful shut down中!")
			return
		case url, ok := <-urlChan:
			if !ok {
				fmt.Println("url Chan被消耗完關閉了!")
				return
			}
			<-workerPool
			go processRequest(ctx, wg, client, url, workerPool, resultChan)

			// TODO: 處理單個請求
			// 思考：token 的取得和釋放時機
		}
	}
}

// processRequest 處理單個 HTTP 請求
func processRequest(
	ctx context.Context,
	wg *sync.WaitGroup,
	client *http.Client,
	url string,
	workerPool chan<- struct{},
	resultChan chan<- RequestResult,
) {
	wg.Add(1)
	defer func() { workerPool <- struct{}{} }()
	defer wg.Done()

	startTime := time.Now()

	// TODO: 實現 HTTP 請求邏輯
	// 1. 創建帶 context 的請求
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		resultChan <- RequestResult{
			URL:      url,
			Duration: time.Since(startTime),
			Error:    err,
		}
	}

	// 2. 發送請求並測量時間
	// TODO: 使用 client.Do(req)
	_, err = client.Do(req)

	// 3. 讀取響應大小
	// TODO: 讀取 response body 並計算大小

	// 4. 處理錯誤情況

	// 5. 返回 RequestResult
	resultChan <- RequestResult{
		URL:      url,
		Duration: time.Since(startTime),
		// TODO: 填入其他欄位
	}
}

// resultCollector 收集和顯示結果
func resultCollector(resultChan <-chan RequestResult, stats *BatchStats, doneChan chan<- struct{}) {
	defer func() { doneChan <- struct{}{} }()

	for result := range resultChan {
		stats.AddResult(result)

		if result.Error != nil {
			fmt.Printf("❌ %s -> Error: %v (%v)\n",
				result.URL,
				result.Error,
				result.Duration,
			)
		} else {
			fmt.Printf("✅ %s -> %d (%v, %d bytes)\n",
				result.URL,
				result.StatusCode,
				result.Duration,
				result.Size,
			)
		}
	}
}

// 預期功能：
// 1. 並發發送多個 HTTP 請求
// 2. 控制最大並發數量（避免過載）
// 3. 處理請求超時和錯誤
// 4. 即時顯示處理進度
// 5. 統計成功率、平均響應時間等指標
// 6. 支援取消操作

// 學習重點：
// 1. Context 的使用（超時、取消）
// 2. HTTP Client 的並發安全性
// 3. 錯誤處理和重試機制
// 4. 資源限制（連接池、併發數）
// 5. 性能監控和統計

// 測試方式：
// go run 02_network_request_processing.go
