package main

import (
	"fmt"
	"time"
)

/*
=== 練習任務：無緩衝 Channel 實作 ===

情境說明：
餐廳老闆想要測試廚師的工作效率，他會給廚師一個任務，
廚師完成後會回報一個數字（代表完成時間）。

角色設定：
- 主程式 = 餐廳老闆
- Goroutine = 廚師

請根據以下 pseudo code 完成實作：

=== 中文 Pseudo Code ===
1. 建立一個可以傳送整數的 Channel
2. 建立一個 Goroutine 函數，這個函數會：
   - 等待 2 秒（模擬工作時間）
   - 透過 Channel 發送數字 100（代表完成時間）
3. 主程式會：
   - 啟動這個 Goroutine
   - 從 Channel 接收數字
   - 印出接收到的數字

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== 無緩衝 Channel 練習 ===")
	fmt.Println("餐廳老闆：開始測試廚師效率...")

	// TODO: 1. 建立一個可以傳送整數的 Channel
	// 提示：使用 make(chan int)
	ch := make(chan int)

	// TODO: 2. 啟動 Goroutine，傳入 Channel
	// 提示：使用 go 關鍵字
	go cookAndReport(ch)

	// TODO: 3. 從 Channel 接收數字
	// 提示：使用 <- 操作符
	received := <-ch

	// TODO: 4. 印出接收到的數字
	// 提示：使用 fmt.Printf
	fmt.Printf("接收到的數字: %d", received)

	fmt.Println("老闆：測試完成！")
}

// TODO: 5. 建立廚師函數
// 函數名稱：cookAndReport
// 參數：一個可以傳送整數的 Channel
// 功能：
//   - 印出 "廚師：開始工作..."
//   - 等待 2 秒
//   - 印出 "廚師：工作完成！"
//   - 透過 Channel 發送數字 100
// 提示：使用 time.Sleep(2 * time.Second) 等待
// 提示：使用 channel <- 100 發送資料

func cookAndReport(ch chan int) {
	fmt.Println("廚師：開始工作...")
	time.Sleep(2 * time.Second)
	fmt.Println("廚師：工作完成！")

	ch <- 100
}
