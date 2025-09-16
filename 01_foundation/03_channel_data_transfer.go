package main

import (
	"fmt"
	"time"
)

/*
=== 情境說明 ===
餐廳廚房的情境，但這次 Channel 用來傳送資料：

角色設定：
- 主程式 = 餐廳老闆/經理
- 廚師 = 負責準備菜餚的廚師 (Goroutine)
- Channel = 傳送菜餚資料的管道

情境描述：
- 廚師準備好菜餚後，透過 Channel 傳送菜餚的詳細資訊
- 老闆接收這些資料，可以知道每道菜的具體內容
*/

func main() {
	fmt.Println("=== Channel 用來傳送資料 ===")
	fmt.Println("餐廳老闆：開始營業準備...")

	// 建立一個 Channel 來接收菜餚資料
	// 這裡我們傳送的是結構化的資料
	dishChannel := make(chan Dish)

	// 啟動廚師，讓他準備菜餚並傳送資料
	go cookAndSendDish(dishChannel)

	// 老闆接收菜餚資料
	dish := <-dishChannel // 從 Channel 接收菜餚資料
	fmt.Printf("老闆收到菜餚：%s\n", dish.Name)
	fmt.Printf("菜餚描述：%s\n", dish.Description)
	fmt.Printf("準備時間：%v\n", dish.PrepTime)
	fmt.Printf("價格：$%d\n", dish.Price)

	fmt.Println("老闆：太好了！可以開始營業了！")
}

// 定義菜餚的資料結構
type Dish struct {
	Name        string
	Description string
	PrepTime    time.Duration
	Price       int
}

func cookAndSendDish(dishChannel chan Dish) {
	fmt.Println("廚師：開始準備義大利麵...")
	time.Sleep(1 * time.Second) // 模擬準備時間
	fmt.Println("廚師：義大利麵完成！")

	// 建立菜餚資料
	dish := Dish{
		Name:        "義大利麵",
		Description: "經典番茄肉醬義大利麵，搭配新鮮羅勒",
		PrepTime:    1 * time.Second,
		Price:       15,
	}

	// 透過 Channel 傳送菜餚資料給老闆
	dishChannel <- dish
}
