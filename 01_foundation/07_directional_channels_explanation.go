package main

import (
	"fmt"
	"time"
)

/*
=== Channel 方向性概念說明 ===

情境說明：
餐廳老闆想要建立一個更安全的系統，讓不同的角色有不同的權限：
- 廚師只能發送資料（報告完成狀態）
- 老闆只能接收資料（查看報告）

=== Channel 方向性語法 ===

1. 雙向 Channel（預設）：
   ch := make(chan string)
   可以發送：ch <- "資料"
   可以接收：data := <-ch

2. 只能發送的 Channel：
   func sendOnly(ch chan<- string) {
       ch <- "資料"  // ✅ 可以發送
       // data := <-ch  // ❌ 編譯錯誤！不能接收
   }

3. 只能接收的 Channel：
   func receiveOnly(ch <-chan string) {
       data := <-ch  // ✅ 可以接收
       // ch <- "資料"  // ❌ 編譯錯誤！不能發送
   }

=== 為什麼需要方向性？ ===
- 提高程式安全性
- 明確函數職責
- 防止意外操作
- 讓程式碼更容易理解

*/

func main() {
	fmt.Println("=== Channel 方向性概念展示 ===")

	// 建立一個雙向 Channel
	ch := make(chan string)

	// 啟動廚師（只能發送）
	go cookAndReport(ch)

	// 老闆接收資料
	message := <-ch
	fmt.Printf("老闆收到：%s\n", message)

	fmt.Println("方向性測試完成！")
}

// 廚師函數：只能發送資料
func cookAndReport(ch chan<- string) {
	fmt.Println("廚師：開始工作...")
	time.Sleep(2 * time.Second)
	fmt.Println("廚師：工作完成！")

	// 只能發送，不能接收
	ch <- "工作完成"

	// 如果嘗試接收會編譯錯誤：
	// message := <-ch  // ❌ 這行會造成編譯錯誤
}

// 老闆函數：只能接收資料
func receiveReport(ch <-chan string) {
	// 只能接收，不能發送
	message := <-ch
	fmt.Printf("老闆收到報告：%s\n", message)

	// 如果嘗試發送會編譯錯誤：
	// ch <- "回應"  // ❌ 這行會造成編譯錯誤
}
