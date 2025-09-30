package main

import (
	"fmt"
	"time"
)

// 情境：模擬一個資料處理服務
// 角色：
// - 主程式：服務的控制中心，負責啟動工作和處理超時
// - Worker Goroutine：負責執行耗時的資料處理工作
// - Cancel Channel：用來傳遞取消信號

func main() {
	fmt.Println("=== 取消模式練習 ===")

	// TODO: 步驟 1 - 創建取消用的 channel
	// 提示：根據我們剛才討論的，應該使用什麼類型？
	// var cancel chan ___
	var cancel chan struct{} = make(chan struct{})

	fmt.Println("開始資料處理工作...")

	// TODO: 步驟 2 - 啟動 worker goroutine
	// 提示：使用 go 關鍵字啟動 dataProcessor 函數
	go dataProcessor(cancel)
	go dataProcessor(cancel)

	// TODO: 步驟 3 - 設定 3 秒超時機制
	// 提示：使用 time.After 或 time.Sleep + goroutine
	// 3 秒後向 cancel channel 發送取消信號
	go cancelAfter3Seconds(cancel)

	// TODO: 步驟 4 - 等待工作完成或被取消
	// 提示：給主程式一些時間來觀察結果
	time.Sleep(5 * time.Second)

	fmt.Println("主程式結束")
}
func cancelAfter3Seconds(cancel chan<- struct{}) {
	timeout := time.After(3 * time.Second)
	fmt.Println("開始等待三秒鐘")
	<-timeout
	fmt.Println("三秒鐘已到，傳送取消訊號！")
	// cancel <- struct{}{}
	close(cancel)

}

// dataProcessor 模擬一個需要長時間運行的資料處理工作
// 參數：cancel - 接收取消信號的 channel
func dataProcessor(cancel <-chan struct{}) {
	// TODO: 步驟 5 - 實現資料處理邏輯
	// 需求：
	// 1. 使用 defer 確保資源清理
	// 2. 使用 for loop 模擬持續的工作
	// 3. 在每次迴圈中使用 select 檢查取消信號
	// 4. 如果收到取消信號，要優雅地結束工作
	// 5. 每次工作迭代間隔 500 毫秒

	defer func() {
		fmt.Println("🧹 資源清理完成")
	}()

	fmt.Println("📊 開始處理資料...")

	// TODO: 實現這裡的邏輯
	// 提示結構：
	for i := 1; i <= 20; i++ { // 模擬 20 個工作單元
		select {
		case <-cancel:
			fmt.Println("❌ 收到取消信號，停止處理")
			return
		default:
			fmt.Printf("🔄 處理工作單元 %d/20\n", i)
		}
		time.Sleep(time.Duration(300) * time.Millisecond)
	}
}

// 預期輸出：
// === 取消模式練習 ===
// 開始資料處理工作...
// 📊 開始處理資料...
// 🔄 處理工作單元 1/20
// 🔄 處理工作單元 2/20
// ... (大約 3 秒後)
// ❌ 收到取消信號，停止處理
// 🧹 資源清理完成
// 主程式結束

// 學習重點：
// 1. chan struct{} 的使用方式
// 2. select 語句處理取消信號
// 3. defer 確保資源清理
// 4. 優雅的 goroutine 終止
// 5. 非阻塞的取消檢查
