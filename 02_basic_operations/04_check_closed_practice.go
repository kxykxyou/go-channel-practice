package main

import (
	"fmt"
	"time"
)

/*
=== 練習任務：檢查 Channel 是否已關閉 ===

情境說明：
餐廳老闆想要學習如何檢查 Channel 是否已關閉：
- 使用 value, ok := <-ch 檢查
- 使用 for range 迴圈處理
- 理解不同的檢查方法

角色設定：
- 主程式 = 餐廳老闆
- Goroutine = 廚師

=== 中文 Pseudo Code ===
1. 建立一個 Channel
2. 啟動廚師 Goroutine，讓它發送多個資料後關閉
3. 主程式使用 value, ok 方式檢查
4. 重複測試，但使用 for range 方式

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== 檢查 Channel 是否已關閉練習 ===")

	// TODO: 1. 測試 value, ok 方式
	fmt.Println("1. 使用 value, ok 方式檢查:")

	// TODO: 建立 Channel
	// 提示：使用 make(chan string)
	ch := make(chan string)

	// TODO: 啟動廚師 Goroutine
	// 提示：使用 go 關鍵字
	go cookMultipleAndClose(ch)

	// TODO: 使用 for 迴圈持續接收資料
	// 提示：使用 for { ... }
	for {
		// TODO: 在迴圈中接收資料並檢查
		// 提示：使用 value, ok := <-channel

		// TODO: 如果 ok 為 false，跳出迴圈
		// 提示：使用 if !ok { break }

		// TODO: 印出接收到的資料
		// 提示：使用 fmt.Printf("收到: %s\n", value)
		value, ok := <-ch
		if ok {
			fmt.Printf("收到: %s\n", value)
		} else {
			break
		}
	}

	// TODO: 2. 測試 for range 方式
	fmt.Println("\n2. 使用 for range 方式檢查:")

	// TODO: 建立 Channel
	// 提示：使用 make(chan string)
	ch2 := make(chan string)

	// TODO: 啟動廚師 Goroutine
	// 提示：使用 go 關鍵字
	go cookMultipleAndClose(ch2)
	for value := range ch2 {
		fmt.Printf("收到: %s\n", value)
	}

	// TODO: 使用 for range 接收資料
	// 提示：使用 for value := range channel { ... }

	// TODO: 在迴圈中印出接收到的資料
	// 提示：使用 fmt.Printf("收到: %s\n", value)

	fmt.Println("檢查關閉狀態測試完成！")
}

// TODO: 建立廚師函數
// 函數名稱：cookMultipleAndClose
// 參數：chan string（發送 Channel）
// 功能：
//   - 印出 "廚師：開始工作..."
//   - 發送 "義大利麵" 到 Channel
//   - 等待 500 毫秒
//   - 發送 "沙拉" 到 Channel
//   - 等待 500 毫秒
//   - 發送 "湯" 到 Channel
//   - 等待 500 毫秒
//   - 印出 "廚師：所有菜都完成了"
//   - 關閉 Channel
//   - 印出 "廚師：Channel 已關閉"
// 提示：使用 time.Sleep(500 * time.Millisecond)
// 提示：使用 channel <- "菜名"
// 提示：使用 close(channel)

func cookMultipleAndClose(ch chan string) {

	fmt.Println("廚師：開始工作...")
	//   - 發送 "義大利麵" 到 Channel
	ch <- "義大利麵"

	//   - 等待 500 毫秒
	time.Sleep(500 * time.Millisecond)
	//   - 發送 "沙拉" 到 Channel

	ch <- "沙拉"
	//   - 等待 500 毫秒
	time.Sleep(500 * time.Millisecond)

	//   - 發送 "湯" 到 Channel
	ch <- "湯"
	//   - 等待 500 毫秒
	time.Sleep(500 * time.Millisecond)

	fmt.Println("廚師：所有菜都完成了")
	//   - 關閉 Channel
	close(ch)

	fmt.Println("廚師：Channel 已關閉")

}
