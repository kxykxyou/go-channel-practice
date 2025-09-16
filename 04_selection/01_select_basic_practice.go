package main

import (
	"fmt"
	"time"
)

// === Select 語句基本用法練習 ===
// 情境：你是一個客服中心的總機，需要同時處理來自不同部門的請求

func main() {
	fmt.Println("== Select Basic Usage Practice ==")

	// 建立不同部門的通訊 channel
	salesChannel := make(chan string) // 業務部門
	techChannel := make(chan string)  // 技術部門
	hrChannel := make(chan string)    // 人資部門

	// 模擬不同部門在不同時間發送請求
	go func() {
		time.Sleep(100 * time.Millisecond)
		salesChannel <- "業務部：需要客戶資料"
	}()

	go func() {
		time.Sleep(200 * time.Millisecond)
		techChannel <- "技術部：系統需要維護"
	}()

	go func() {
		time.Sleep(50 * time.Millisecond)
		hrChannel <- "人資部：需要審核請假單"
	}()

	// TODO: 使用 select 語句同時監聽三個部門的請求
	// 提示：需要處理 3 個請求，可能需要用到迴圈

	// 期望輸出順序（根據時間）：
	// 1. 人資部的請求（50ms 後）
	// 2. 業務部的請求（100ms 後）
	// 3. 技術部的請求（200ms 後）

	/*
		你的實作區域：

		建議步驟：
		1. 建立一個迴圈來處理多個請求
		2. 在迴圈中使用 select 語句
		3. 為每個 channel 建立對應的 case
		4. 收到請求後印出處理訊息
		5. 考慮如何結束迴圈（處理完所有請求後）


		思考問題：
		- 如果多個 channel 同時準備好，select 會選擇哪一個？
		- 如何確保所有請求都被處理？
		- 是否需要計數器來追蹤處理的請求數量？
	*/
	done := false
	for !done {
		select {
		case msg := <-salesChannel:
			fmt.Println(msg)
		case msg := <-techChannel:
			fmt.Println(msg)
		case msg := <-hrChannel:
			fmt.Println(msg)
		case <-time.After(3 * time.Second):
			done = true
		}
	}

	fmt.Println("客服中心下班，結束服務")
}
