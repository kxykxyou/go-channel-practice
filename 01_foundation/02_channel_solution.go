package main

import (
	"fmt"
	"time"
)

/*
=== 情境說明 ===
同樣的餐廳廚房情境，但這次使用 Channel 來解決通訊問題：

角色設定：
- 主程式 = 餐廳老闆/經理
- 廚師1 = 負責準備義大利麵的廚師 (Goroutine)
- 廚師2 = 負責準備沙拉的廚師 (Goroutine)
- Channel = 廚師與老闆之間的通訊管道

Channel 的作用：
- 讓廚師可以主動通知老闆工作完成
- 讓老闆可以確切知道每個廚師的狀態
- 不需要猜測等待時間
*/

func main() {
	fmt.Println("=== 使用 Channel 的情況 ===")
	fmt.Println("餐廳老闆：開始營業準備，派廚師們去準備菜餚...")

	// 建立一個 Channel 來接收完成訊息
	// make(chan string) 建立一個可以傳遞 string 類型的 Channel
	done := make(chan string)

	// 啟動兩個廚師，並傳入 Channel 讓他們可以回報狀態
	go cookDish1WithChannel(done)
	go cookDish2WithChannel(done)

	// 老闆等待兩個廚師完成
	// 這裡會收到兩次完成訊息
	for i := 0; i < 2; i++ {
		message := <-done // 從 Channel 接收訊息，這會阻塞等待
		fmt.Printf("老闆收到通知：%s\n", message)
	}

	fmt.Println("老闆：太好了！所有菜都準備好了，可以開始營業！")
}

func cookDish1WithChannel(done chan string) {
	fmt.Println("廚師1：開始準備義大利麵...")
	time.Sleep(1 * time.Second) // 模擬準備時間
	fmt.Println("廚師1：義大利麵完成！")

	// 透過 Channel 發送完成訊息給老闆
	done <- "義大利麵完成"
}

func cookDish2WithChannel(done chan string) {
	fmt.Println("廚師2：開始準備沙拉...")
	time.Sleep(800 * time.Millisecond) // 模擬準備時間
	fmt.Println("廚師2：沙拉完成！")

	// 透過 Channel 發送完成訊息給老闆
	done <- "沙拉完成"
}
