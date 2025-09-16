// package main

// import (
// 	"fmt"
// 	"runtime"
// 	"sync"
// )

// // === Fan-in / Fan-out 模式練習 ===
// // 情境：數據分析公司需要處理大量的數字運算

// func main() {
// 	fmt.Println("== Fan-in / Fan-out Pattern Practice ==")

// 	// 模擬大量需要處理的數據
// 	numbers := make([]int, 100)
// 	for i := 0; i < 100; i++ {
// 		numbers[i] = i + 1
// 	}
// 	var workerNumber int = runtime.NumCPU()

// 	fmt.Printf("CPU 核心數：%d\n", runtime.NumCPU())
// 	fmt.Printf("要處理的數據量：%d\n", len(numbers))

// 	// TODO: 實作 Fan-out / Fan-in 模式

// 	/*
// 		任務：計算每個數字的平方，並統計總和

// 		架構設計：
// 		1. Job Dispatcher (Fan-out)
// 		   - 將所有數字分發到工作 channel

// 		2. Multiple Workers
// 		   - 每個 worker 計算數字的平方
// 		   - Worker 數量 = CPU 核心數

// 		3. Result Collector (Fan-in)
// 		   - 收集所有 worker 的結果
// 		   - 計算最終總和

// 		期望行為：
// 		- 啟動 N 個 worker（N = CPU 核心數）
// 		- 所有 worker 並行處理數據
// 		- 最後輸出總和：1² + 2² + ... + 100² = 338350

// 		實作要求：
// 		1. 使用 runtime.NumCPU() 決定 worker 數量
// 		2. 使用 WaitGroup 等待所有 worker 完成
// 		3. 測量處理時間，比較單執行緒和多執行緒的差異
// 		4. 加入適當的除錯訊息顯示 worker 工作狀況

// 		思考問題：
// 		- 如何確保所有 worker 都完成工作？
// 		- 如何避免結果 channel 的死鎖？
// 		- Worker 應該何時結束工作？
// 	*/

// 	// 你的實作區域：
// 	wg := &sync.WaitGroup{}

// 	jobCh := make(chan int)
// 	resultCh := make(chan int)

// 	go putJob(jobCh, numbers)

// 	for num := 0; num < workerNumber; num++ {
// 		wg.Add(1)
// 		go worker(jobCh, resultCh, wg)
// 	}

// 	sumCh := make(chan int)

// 	go consumeResult(sumCh, resultCh)

// 	wg.Wait()

// 	close(resultCh)

// 	fmt.Println("所有數據處理完成！")
// 	fmt.Printf("數據總和: %d", <-sumCh)
// 	close(sumCh)

// }

// func putJob(jobCh chan<- int, numbers []int) {
// 	for i := 0; i < len(numbers); i++ {
// 		jobCh <- numbers[i]
// 	}
// 	close(jobCh)
// }

// func worker(jobCh <-chan int, resultCh chan<- int, wg *sync.WaitGroup) {
// 	defer wg.Done()

// 	for jobInt := range jobCh {
// 		// time.Sleep(100 * time.Millisecond)
// 		resultCh <- jobInt * jobInt
// 	}

// }

// func consumeResult(sumCh chan<- int, resultCh <-chan int) {
// 	sum := 0
// 	for result := range resultCh {
// 		sum += result
// 	}

// 	sumCh <- sum

// }
