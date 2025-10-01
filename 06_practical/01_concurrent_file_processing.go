package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// 檔案處理結果結構
type FileResult struct {
	FilePath  string
	WordCount int
	LineCount int
	Size      int64
	Duration  time.Duration
}

// 檔案處理錯誤結構
type FileError struct {
	FilePath string
	Error    error
}

// 處理統計結構
type ProcessStats struct {
	Mu            *sync.Mutex
	TotalFiles    int
	ProcessedOK   int
	ProcessedErr  int
	TotalWords    int
	TotalLines    int
	TotalSize     int64
	TotalDuration time.Duration
}

func (s *ProcessStats) UpdateSuccessResult(result FileResult) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.TotalFiles += 1
	s.ProcessedOK += 1
	s.TotalWords += result.WordCount
	s.TotalLines += result.LineCount
	s.TotalSize += result.Size
}

func (s *ProcessStats) UpdateErrorResult(e FileError) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.TotalFiles += 1
	s.ProcessedErr += 1
}

func main() {
	fmt.Println("=== 並發檔案處理實戰 ===")

	// 檢查命令行參數
	if len(os.Args) < 2 {
		fmt.Println("使用方式: go run program.go <目錄路径>")
		return
	}

	targetDir := os.Args[1]
	workerLimit := 3
	nextTab := "\n    "
	outputFormat := "File Path: %s" + nextTab + "Word Count: %d" + nextTab + "Line Count: %d" + nextTab + "Size: %d" + nextTab + "Duration: %f" + "\n"

	stats := &ProcessStats{
		Mu:            &sync.Mutex{},
		TotalFiles:    0,
		ProcessedOK:   0,
		ProcessedErr:  0,
		TotalWords:    0,
		TotalLines:    0,
		TotalSize:     0,
		TotalDuration: 0,
	}

	// TODO: 步驟 1 - 創建所有必要的 channels
	// fileChan: 傳遞待處理的檔案路径
	// resultChan: 傳遞處理成功的結果
	// errorChan: 傳遞處理錯誤
	// workerPool: 控制並發 worker 數量（建議 3-5 個）
	// cancelChan: 處理取消信號
	fileChan := make(chan string)
	resultChan := make(chan FileResult)
	errorChan := make(chan FileError)
	workerPool := make(chan struct{}, workerLimit)
	cancelChan := make(chan struct{})

	// initial worker pool token
	for i := 0; i < workerLimit; i++ {
		workerPool <- struct{}{}
	}

	// TODO: 步驟 2 - 啟動檔案掃描器
	// go fileScanner(targetDir, fileChan, cancelChan)
	go fileScanner(targetDir, fileChan, cancelChan)

	// TODO: 步驟 3 - 啟動 worker pool

	// 建議啟動 3-5 個 worker
	go WorkerPoolPattern(targetDir, fileChan, resultChan, errorChan, workerPool, cancelChan)

	// TODO: 步驟 4 - 啟動進度追蹤器
	go progressReporter(stats)

	// TODO: 步驟 5 - 主程式收集結果
	// 使用 select 監聽 resultChan 和 errorChan
	// 統計處理結果和錯誤
	// 顯示最終報告
	done := false
	for !done {
		select {
		case err := <-errorChan:
			stats.UpdateErrorResult(err)
			fmt.Printf("處理檔案 %s 發生錯誤: %s\n", err.FilePath, err.Error)
		case result, ok := <-resultChan:
			if ok {
				stats.UpdateSuccessResult(result)
				fmt.Printf(outputFormat, result.FilePath, result.WordCount, result.LineCount, result.Size, result.Duration.Seconds())
			} else {
				done = true
			}
		}
	}

	fmt.Println("檔案處理完成！")
}

// fileScanner 掃描目錄中的所有 .txt 檔案
func fileScanner(targetDir string, filePathChan chan<- string, cancelChan <-chan struct{}) {
	defer close(filePathChan)

	// TODO: 實現目錄掃描邏輯
	// 1. 使用 filepath.Walk 遍歷目錄
	// 2. 篩選 .txt 檔案
	// 3. 發送檔案路径到 fileChan
	// 4. 檢查 cancelChan 取消信號

	fmt.Println("📂 開始掃描目錄:", targetDir)

	// 提示：使用 filepath.Walk
	filepath.Walk(targetDir, func(path string, info os.FileInfo, err error) error {
		// 檢查取消信號
		select {
		case <-cancelChan:
			return fmt.Errorf("掃描被取消")
		default:
			if strings.HasSuffix(info.Name(), ".txt") {
				filePathChan <- filepath.Join(targetDir, info.Name())
			}
		}

		// 處理檔案邏輯
		return nil
	})

}

// fileWorker 處理單一檔案
func WorkerPoolPattern(
	targetDir string,
	fileChan <-chan string,
	resultChan chan<- FileResult,
	errorChan chan<- FileError,
	workerPool chan struct{},
	cancelChan <-chan struct{},
) {
	wg := &sync.WaitGroup{}
	defer close(resultChan)
	defer wg.Wait()

	// TODO: 實現 worker 邏輯
	// 1. 從 workerPool 取得工作權限
	// 2. 從 fileChan 接收檔案路径
	// 3. 處理檔案（讀取、統計字數行數）
	// 4. 發送結果到 resultChan 或錯誤到 errorChan
	// 5. 釋放 workerPool 權限
	// 6. 檢查取消信號

	for {
		select {
		case <-cancelChan:
			return
		default:
			filePath, ok := <-fileChan
			if !ok {
				return // fileChan 已關閉
			}

			// 處理檔案
			wg.Add(1)
			go processFile(workerPool, filePath, errorChan, resultChan, wg)

		}
	}
}

// processFile 處理單個檔案，返回統計結果
func processFile(workerPool chan struct{}, filePath string, errorChan chan<- FileError, resultChan chan<- FileResult, wg *sync.WaitGroup) {
	defer wg.Done()
	startTime := time.Now()

	// 取得工作權限
	<-workerPool
	defer func() { workerPool <- struct{}{} }() // 確保權限被釋放

	// TODO: 實現檔案處理邏輯
	// 1. 讀取檔案內容
	f, err := os.ReadFile(filePath)
	if err != nil {
		errorChan <- FileError{filePath, err}
		return
	}

	// 2. 統計字數（按空格分割）
	wc := len(strings.Fields(string(f)))
	// 3. 統計行數（按換行分割）

	lc := strings.Count(string(f), "\n")
	// 4. 獲取檔案大小

	info, err := os.Stat(filePath)
	if err != nil {
		errorChan <- FileError{filePath, err}
		return
	}
	size := info.Size()
	// 5. 計算處理時間

	result := FileResult{
		FilePath:  filePath,
		WordCount: wc,
		LineCount: lc,
		Size:      size,
		Duration:  time.Since(startTime),
	}

	resultChan <- result
}

// progressReporter 顯示處理進度
func progressReporter(stats *ProcessStats) {
	// TODO: 實現進度顯示
	// 1. 定期更新進度（每秒一次）
	// 2. 顯示處理速度、剩餘時間等
	// 3. 使用簡單的進度條或百分比

	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		// 顯示進度
		fmt.Printf("\r📊 已處理: %d 成功, %d 錯誤，成功率: %d/%d", stats.ProcessedOK, stats.ProcessedErr, stats.ProcessedOK, stats.TotalFiles)
	}
}

// 預期功能：
// 1. 掃描指定目錄的所有 .txt 檔案
// 2. 並發處理每個檔案（字數統計、行數統計）
// 3. 實時顯示處理進度
// 4. 收集所有錯誤但不中斷處理
// 5. 顯示最終統計報告

// 測試方式：
// 1. 創建一個測試目錄，放入幾個 .txt 檔案
// 2. go run program.go /path/to/test/directory
// 3. 觀察並發處理和進度顯示
