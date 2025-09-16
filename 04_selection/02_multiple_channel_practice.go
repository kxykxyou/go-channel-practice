package main

import (
	"fmt"
	"time"
)

// === 多個 Channel 的選擇練習 ===
// 情境：拍賣會現場，多個買家同時出價，主持人需要公平處理

func main() {
	fmt.Println("== Multiple Channel Selection Practice ==")

	// 建立三個買家的出價 channel
	buyer1 := make(chan string)
	buyer2 := make(chan string)
	buyer3 := make(chan string)

	// 模擬三個買家同時出價（相同的延遲時間）
	go func() {
		time.Sleep(100 * time.Millisecond)
		buyer1 <- "買家A：出價 $1000"
	}()

	go func() {
		time.Sleep(100 * time.Millisecond) // 注意：同樣的延遲時間！
		buyer2 <- "買家B：出價 $1200"
	}()

	go func() {
		time.Sleep(100 * time.Millisecond) // 注意：同樣的延遲時間！
		buyer3 <- "買家C：出價 $1100"
	}()

	// TODO: 實作拍賣會主持人的邏輯
	counter := 0
	for counter < 3 {
		select {
		case msg := <-buyer1:
			fmt.Println(msg)
			counter++
		case msg := <-buyer2:
			fmt.Println(msg)
			counter++
		case msg := <-buyer3:
			fmt.Println(msg)
			counter++
		}
	}

	/*
		你的實作區域：

		任務要求：
		1. 使用 select 語句處理三個買家的出價
		2. 收到出價後印出 "主持人：收到 [出價內容]"
		3. 處理完所有出價後結束

		觀察重點：
		- 由於三個 goroutine 都在 100ms 後同時準備好
		- select 應該會隨機選擇其中一個來處理
		- 多次執行應該會看到不同的處理順序

		思考問題：
		1. 如何確保所有三個出價都被處理？
		2. 你會使用什麼策略來結束程式？
		3. 如何驗證 select 的隨機性？

		提示：你可以使用計數器或是超時機制
	*/

	fmt.Println("拍賣會結束！")
}
