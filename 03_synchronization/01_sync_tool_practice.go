package main

import (
	"fmt"
	"time"
)

/*
=== 練習任務：Channel 作為同步工具 ===

情境說明：
餐廳老闆想要確保所有廚師都完成工作後才開始營業：
- 多個廚師同時工作
- 老闆需要等待所有廚師完成
- 使用 Channel 來同步所有廚師的完成狀態

角色設定：
- 主程式 = 餐廳老闆
- 多個 Goroutine = 廚師們

=== 中文 Pseudo Code ===
1. 建立一個 Channel 來接收完成信號
2. 啟動多個廚師 Goroutine
3. 每個廚師完成後發送信號
4. 老闆等待所有廚師完成
5. 開始營業

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== Channel 作為同步工具練習 ===")
	fmt.Println("餐廳老闆：開始準備營業，派廚師們去工作...")

	// TODO: 1. 建立一個 Channel 來接收完成信號
	// 提示：使用 make(chan string)
	ch := make(chan string)

	// TODO: 2. 定義廚師數量
	// 提示：使用 const 或變數，例如：chefCount := 3
	const chefCount = 3

	// TODO: 3. 啟動多個廚師 Goroutine
	// 提示：使用 for 迴圈，例如：for i := 0; i < chefCount; i++
	// 提示：在迴圈中使用 go 關鍵字啟動 Goroutine
	for i := 0; i < chefCount; i++ {
		go chef(ch, i)
	}

	// TODO: 4. 老闆等待所有廚師完成
	// 提示：使用 for 迴圈接收 chefCount 次信號
	// 提示：使用 <- 操作符接收信號
	for i := 0; i < chefCount; i++ {
		msg := <-ch
		fmt.Println(msg)
	}

	// TODO: 5. 印出 "所有廚師都完成了！可以開始營業！"

	fmt.Println("同步測試完成！")
}

// TODO: 6. 建立廚師函數
// 函數名稱：chef
// 參數：chan string（發送完成信號的 Channel）, int（廚師編號）
// 功能：
//   - 印出 "廚師[編號]：開始工作..."
//   - 等待隨機時間（1-3秒）
//   - 印出 "廚師[編號]：工作完成！"
//   - 發送完成信號到 Channel
//
// 提示：使用 time.Sleep(time.Duration(1+編號) * time.Second)
// 提示：使用 channel <- "廚師[編號]完成"
func chef(ch chan<- string, number int) {
	fmt.Printf("廚師 %d: 開始工作...\n", number)
	time.Sleep(time.Duration(1+number) * time.Second)
	fmt.Printf("廚師 %d: 工作完成...\n", number)

	ch <- fmt.Sprintf("廚師 %d: 工作完成！", number)

}
