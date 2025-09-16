package main

import (
	"fmt"
)

/*
=== 練習任務：接收操作深入理解 ===

情境說明：
餐廳老闆想要測試不同情況下的接收操作：
- 測試接收資料並使用
- 測試只接收信號（忽略資料）
- 理解接收操作的阻塞特性

角色設定：
- 主程式 = 餐廳老闆
- Goroutine = 廚師

=== 中文 Pseudo Code ===
1. 建立一個 Channel
2. 啟動廚師 Goroutine，讓它發送資料
3. 主程式接收資料並使用
4. 重複測試，但只接收信號
5. 觀察兩種接收方式的差異

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== 接收操作練習 ===")

	// TODO: 1. 測試接收資料並使用
	fmt.Println("1. 測試接收資料並使用:")

	// TODO: 建立 Channel
	// 提示：使用 make(chan string)

	// TODO: 啟動廚師 Goroutine
	// 提示：使用 go 關鍵字

	// TODO: 接收資料並存到變數
	// 提示：使用 data := <-channel

	// TODO: 印出接收到的資料
	// 提示：使用 fmt.Printf("收到資料: %s\n", data)

	// TODO: 2. 測試只接收信號（忽略資料）
	fmt.Println("\n2. 測試只接收信號（忽略資料）:")

	// TODO: 建立 Channel
	// 提示：使用 make(chan string)

	// TODO: 啟動廚師 Goroutine
	// 提示：使用 go 關鍵字

	// TODO: 只接收信號，不存到變數
	// 提示：使用 <-channel

	// TODO: 印出 "收到完成信號"
	// 提示：使用 fmt.Println("收到完成信號")

	fmt.Println("\n接收操作測試完成！")
}

// TODO: 建立廚師函數
// 函數名稱：cookAndReport
// 參數：chan string（發送 Channel）
// 功能：
//   - 印出 "廚師：開始工作..."
//   - 等待 1 秒
//   - 印出 "廚師：工作完成！"
//   - 發送 "義大利麵完成" 到 Channel
//   - 印出 "廚師：已回報完成"
// 提示：使用 time.Sleep(1 * time.Second)
// 提示：使用 channel <- "義大利麵完成"
