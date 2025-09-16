package main

import (
	"fmt"
	"time"
)

/*
=== 練習任務：有緩衝 Channel 實作 ===

情境說明：
餐廳老闆想要同時處理多個任務，他不想等待每個廚師完成，
而是希望廚師完成後把結果放在一個「暫存區」，
老闆有空的時候再去檢查結果。

角色設定：
- 主程式 = 餐廳老闆
- Goroutine = 廚師

=== 中文 Pseudo Code ===
1. 建立一個有緩衝的 Channel（可以暫存 3 個結果）
2. 啟動 3 個廚師 Goroutine，每個廚師：
   - 等待不同的時間（1秒、2秒、3秒）
   - 發送不同的數字到 Channel
3. 主程式：
   - 啟動所有廚師後，立即印出 "老闆：開始處理其他事務..."
   - 等待 4 秒（模擬處理其他事務）
   - 然後檢查 Channel 中的結果

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== 有緩衝 Channel 練習 ===")
	fmt.Println("餐廳老闆：開始安排多個廚師工作...")

	// TODO: 1. 建立一個有緩衝的 Channel（可以暫存 3 個結果）
	// 提示：使用 make(chan int, 3)
	ch := make(chan int, 3)

	// TODO: 2. 啟動 3 個廚師 Goroutine
	// 提示：使用 go 關鍵字，分別傳入不同的等待時間和數字
	go cookWithDelay(ch, 1, 1)
	go cookWithDelay(ch, 2, 2)
	go cookWithDelay(ch, 3, 3)

	// TODO: 3. 主程式立即印出 "老闆：開始處理其他事務..."
	fmt.Println("老闆：開始處理其他事務...")

	// TODO: 4. 等待 4 秒（模擬處理其他事務）
	// 提示：使用 time.Sleep(4 * time.Second)
	time.Sleep(4 * time.Second)

	// TODO: 5. 檢查 Channel 中的結果
	// 提示：使用 for 迴圈接收 3 次結果
	// 提示：使用 fmt.Printf 印出結果
	for i := 0; i < 3; i++ {
		result := <-ch
		fmt.Printf("結果: %d \n", result)
	}

	fmt.Println("老闆：所有事務處理完成！")
}

// TODO: 6. 建立廚師函數
// 函數名稱：cookWithDelay
// 參數：一個可以傳送整數的 Channel, 等待時間, 要發送的數字
// 功能：
//   - 印出 "廚師：開始工作，預計需要 X 秒..."
//   - 等待指定時間
//   - 印出 "廚師：工作完成！發送結果 X"
//   - 透過 Channel 發送數字
// 提示：使用 time.Sleep(duration) 等待
// 提示：使用 channel <- number 發送資料

func cookWithDelay(ch chan int, waitingTime int, number int) {
	fmt.Printf("廚師：開始工作，預計需要 %d 秒...\n", waitingTime)
	time.Sleep(time.Duration(waitingTime) * time.Second)
	fmt.Printf("廚師：工作完成！發送結果 %d\n", number)

	ch <- number

}
