package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"
)

// 情境：批次處理多個任務，如果任一任務失敗就停止所有工作

type Result struct {
	TaskID  int
	Success bool
	Data    string
}

func main() {
	fmt.Println("=== 錯誤處理模式練習 ===")

	// TODO: 創建 channels
	// errorChan 用來傳遞錯誤和取消信號
	// resultChan 用來傳遞成功結果
	var errorChan chan error = make(chan error)
	var resultChan chan Result = make(chan Result)
	var cancelChan chan struct{} = make(chan struct{})

	taskIDs := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}

	// TODO: 啟動 workers
	for _, taskId := range taskIDs {
		go taskWorker(taskId, resultChan, errorChan, cancelChan)
	}

	// TODO: 監聽結果和錯誤
	// 使用 select 和 ok 語法
	for i := 0; i < len(taskIDs); i++ {
		select {
		case err := <-errorChan:
			fmt.Println(err)
			close(cancelChan)
		case result := <-resultChan:
			fmt.Printf("任務 %d 結果: %t\n", result.TaskID, result.Success)
		}
	}
	fmt.Println("主程式結束")
}

func taskWorker(taskID int, resultChan chan<- Result, errorChan chan<- error, cancelChan chan struct{}) {
	defer fmt.Printf("🧹 任務 %d 清理完成\n", taskID)

	fmt.Printf("📝 開始任務 %d\n", taskID)

	// TODO: 模擬工作和錯誤處理
	// 1. 隨機處理時間 1-3 秒
	// 2. 30% 機率失敗
	// 3. 檢查取消信號
	seconds := rand.Intn(3) + 1
	select {
	case <-cancelChan:
		fmt.Printf("%d 號worker收到取消訊號，取消任務\n", taskID)
		resultChan <- Result{
			TaskID:  taskID,
			Success: false,
			Data:    string(taskID),
		}
		return
	case <-time.After(time.Duration(seconds) * time.Second):

		if rand.Float64() < 0.3 {
			// 失敗; 產生error
			errorChan <- errors.New(fmt.Sprintf("%d 號任務失敗", taskID))
		} else {
			resultChan <- Result{
				TaskID:  taskID,
				Success: true,
				Data:    string(taskID),
			}
		}
	}
}
