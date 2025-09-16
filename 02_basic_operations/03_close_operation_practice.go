package main

import (
	"fmt"
	"time"
)

/*
=== 練習任務：Channel 關閉操作 ===

情境說明：
餐廳老闆想要測試 Channel 的關閉操作：
- 測試正常關閉 Channel
- 測試關閉後的行為
- 理解關閉的時機和效果

角色設定：
- 主程式 = 餐廳老闆
- Goroutine = 廚師

=== 中文 Pseudo Code ===
1. 建立一個 Channel
2. 啟動廚師 Goroutine，讓它發送資料後關閉 Channel
3. 主程式接收資料並檢查 Channel 狀態
4. 測試關閉後的行為

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== Channel 關閉操作練習 ===")

	// TODO: 1. 建立 Channel
	// 提示：使用 make(chan string)
	ch := make(chan string)

	// TODO: 2. 啟動廚師 Goroutine
	// 提示：使用 go 關鍵字
	go cookAndClose(ch)

	// TODO: 3. 接收資料並檢查 Channel 狀態
	// 提示：使用 value, ok := <-channel
	value, ok := <-ch

	// TODO: 4. 根據 ok 值判斷 Channel 狀態
	// 如果 ok 為 true，印出 "收到資料: [資料內容]"
	// 如果 ok 為 false，印出 "Channel 已關閉"
	// 提示：使用 if ok { ... } else { ... }

	if ok {
		fmt.Printf("收到資料: %s\n", value)
	} else {
		fmt.Printf("Channel 已關閉\n")
	}

	// TODO: 5. 再次嘗試接收資料
	// 提示：使用 value, ok := <-channel
	value2, ok2 := <-ch

	// TODO: 6. 再次檢查 Channel 狀態
	// 提示：使用 if ok { ... } else { ... }
	if ok2 {
		fmt.Printf("收到資料: %s\n", value2)
	} else {
		fmt.Printf("Channel 已關閉\n")
	}

	fmt.Println("關閉操作測試完成！")
}

// TODO: 建立廚師函數
// 函數名稱：cookAndClose
// 參數：chan string（發送 Channel）
// 功能：
//   - 印出 "廚師：開始工作..."
//   - 等待 1 秒
//   - 印出 "廚師：工作完成！"
//   - 發送 "義大利麵完成" 到 Channel
//   - 印出 "廚師：資料已發送"
//   - 等待 1 秒
//   - 印出 "廚師：關閉 Channel"
//   - 關閉 Channel
//   - 印出 "廚師：Channel 已關閉"
//
// 提示：使用 time.Sleep(1 * time.Second)
// 提示：使用 channel <- "義大利麵完成"
// 提示：使用 close(channel)
func cookAndClose(ch chan string) {
	fmt.Println("廚師：開始工作...")
	time.Sleep(1 * time.Second)
	fmt.Println("廚師：工作完成！")

	ch <- "義大利麵完成"

	fmt.Println("廚師：資料已發送")
	time.Sleep(1 * time.Second)
	fmt.Println("廚師：關閉 Channel")
	close(ch)
}
