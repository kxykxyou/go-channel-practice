package main

import (
	"fmt"
	"time"
)

/*
=== 練習任務：Channel 方向性實作 ===

情境說明：
餐廳老闆想要建立一個更安全的系統，讓不同的角色有不同的權限：
- 廚師只能發送資料（報告完成狀態）
- 老闆只能接收資料（查看報告）
- 這樣可以防止廚師意外接收資料，或老闆意外發送資料

角色設定：
- 主程式 = 餐廳老闆
- Goroutine = 廚師

=== 中文 Pseudo Code ===
1. 建立一個雙向 Channel
2. 建立一個只能發送的函數（廚師函數）
3. 建立一個只能接收的函數（老闆函數）
4. 主程式：
   - 啟動廚師 Goroutine
   - 等待接收資料

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== Channel 方向性練習 ===")
	fmt.Println("餐廳老闆：建立安全的通訊系統...")

	// TODO: 1. 建立一個雙向 Channel
	// 提示：使用 make(chan string)
	ch := make(chan string)

	// TODO: 2. 啟動廚師 Goroutine，傳入只能發送的 Channel
	// 提示：使用 go 關鍵字
	// 提示：函數參數應該是 chan<- string（只能發送）
	go cookAndReport(ch)

	// TODO: 3. 主程式接收資料
	// 提示：使用 <- 操作符
	go receiveReport(ch)

	// TODO: 4. 印出接收到的資料

	fmt.Println("老闆：通訊系統測試完成！")
}

// TODO: 5. 建立廚師函數（只能發送）
// 函數名稱：cookAndReport
// 參數：chan<- string（只能發送的 Channel）
// 功能：
//   - 印出 "廚師：開始工作..."
//   - 等待 2 秒
//   - 印出 "廚師：工作完成！"
//   - 發送 "工作完成" 到 Channel
//
// 提示：使用 time.Sleep(2 * time.Second)
// 提示：使用 channel <- "工作完成"
func cookAndReport(ch chan<- string) {
	fmt.Println("廚師：開始工作...")
	time.Sleep(2 * time.Second)
	fmt.Println("廚師：工作完成！")

	ch <- "工作完成"
}

// TODO: 6. 建立老闆函數（只能接收）
// 函數名稱：receiveReport
// 參數：<-chan string（只能接收的 Channel）
// 功能：
//   - 從 Channel 接收資料
//   - 印出接收到的資料
// 提示：使用 message := <-channel
// 提示：使用 fmt.Printf 印出結果

func receiveReport(ch <-chan string) {
	str := <-ch

	fmt.Println(str)
}

/*
=== 方向性語法提示 ===
- chan string        : 雙向 Channel（可以發送和接收）
- chan<- string      : 只能發送的 Channel
- <-chan string      : 只能接收的 Channel
*/
