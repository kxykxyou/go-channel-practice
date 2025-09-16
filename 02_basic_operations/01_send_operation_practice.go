package main

import (
	"fmt"
)

/*
=== 練習任務：發送操作深入理解 ===

情境說明：
餐廳老闆想要測試不同情況下的發送操作：
- 測試無緩衝 Channel 的阻塞行為
- 測試有緩衝 Channel 的非阻塞行為
- 理解發送操作的阻塞特性

角色設定：
- 主程式 = 餐廳老闆
- Goroutine = 廚師

=== 中文 Pseudo Code ===
1. 建立一個無緩衝 Channel
2. 啟動廚師 Goroutine，讓它發送資料
3. 主程式等待 3 秒後才接收資料
4. 觀察發送操作的阻塞行為
5. 重複測試，但使用有緩衝 Channel
6. 觀察緩衝 Channel 的非阻塞行為

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== 發送操作練習 ===")

	// TODO: 1. 測試無緩衝 Channel 的阻塞行為
	fmt.Println("1. 測試無緩衝 Channel 的阻塞行為:")

	// TODO: 建立無緩衝 Channel
	// 提示：使用 make(chan string)

	// TODO: 啟動廚師 Goroutine
	// 提示：使用 go 關鍵字

	// TODO: 主程式等待 3 秒
	// 提示：使用 time.Sleep(3 * time.Second)

	// TODO: 接收資料並印出
	// 提示：使用 <- 操作符

	// TODO: 2. 測試有緩衝 Channel 的非阻塞行為
	fmt.Println("\n2. 測試有緩衝 Channel 的非阻塞行為:")

	// TODO: 建立有緩衝 Channel（緩衝大小為 1）
	// 提示：使用 make(chan string, 1)

	// TODO: 啟動廚師 Goroutine
	// 提示：使用 go 關鍵字

	// TODO: 主程式立即印出 "主程式繼續執行其他任務..."

	// TODO: 主程式等待 2 秒
	// 提示：使用 time.Sleep(2 * time.Second)

	// TODO: 接收資料並印出
	// 提示：使用 <- 操作符

	fmt.Println("\n發送操作測試完成！")
}

// TODO: 建立廚師函數
// 函數名稱：cookAndSend
// 參數：chan string（發送 Channel）
// 功能：
//   - 印出 "廚師：開始工作..."
//   - 等待 1 秒
//   - 印出 "廚師：準備發送資料..."
//   - 發送 "工作完成" 到 Channel
//   - 印出 "廚師：資料已發送"
// 提示：使用 time.Sleep(1 * time.Second)
// 提示：使用 channel <- "工作完成"
