package main

import (
	"fmt"
	"time"
)

// 定義訂單結構
type Order struct {
	ID   int
	Item string
}

/*
=== 情境說明 ===
餐廳老闆學習 Channel 的語法：

角色設定：
- 主程式 = 餐廳老闆/經理
- 廚師 = 負責準備菜餚的廚師 (Goroutine)

學習目標：
- 了解 Channel 的宣告語法
- 了解不同資料型別的 Channel
- 了解 Channel 的基本操作
*/

func main() {
	fmt.Println("=== Channel 語法學習 ===")

	// 1. 宣告不同型別的 Channel
	fmt.Println("1. 宣告不同型別的 Channel:")

	// 字串型別的 Channel
	stringChannel := make(chan string)
	fmt.Println("   stringChannel := make(chan string)")

	// 整數型別的 Channel
	intChannel := make(chan int)
	fmt.Println("   intChannel := make(chan int)")

	// 布林型別的 Channel
	boolChannel := make(chan bool)
	fmt.Println("   boolChannel := make(chan bool)")

	// 自定義結構型別的 Channel
	orderChannel := make(chan Order)
	fmt.Println("   orderChannel := make(chan Order)")

	fmt.Println("\n2. Channel 的基本操作:")

	// 啟動廚師，讓他準備菜餚
	go cookAndSend(stringChannel, intChannel, boolChannel, orderChannel)

	// 老闆接收不同型別的資料
	fmt.Println("   接收字串資料:")
	message := <-stringChannel
	fmt.Printf("   收到: %s\n", message)

	fmt.Println("   接收整數資料:")
	number := <-intChannel
	fmt.Printf("   收到: %d\n", number)

	fmt.Println("   接收布林資料:")
	status := <-boolChannel
	fmt.Printf("   收到: %t\n", status)

	fmt.Println("   接收結構資料:")
	order := <-orderChannel
	fmt.Printf("   收到: ID=%d, Item=%s\n", order.ID, order.Item)

	fmt.Println("\n老闆：學會了 Channel 的語法！")
}

func cookAndSend(strChan chan string, intChan chan int, boolChan chan bool, orderChan chan Order) {
	fmt.Println("廚師：開始準備菜餚...")
	time.Sleep(1 * time.Second)

	// 發送不同型別的資料
	strChan <- "義大利麵完成"
	intChan <- 42
	boolChan <- true
	orderChan <- Order{ID: 1, Item: "義大利麵"}
}
