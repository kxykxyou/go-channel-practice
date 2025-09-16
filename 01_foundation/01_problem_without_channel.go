package main

import (
	"fmt"
	"time"
)

/*
=== 情境說明 ===
這是一個餐廳廚房的情境模擬：

角色設定：
- 主程式 = 餐廳老闆/經理
- 廚師1 = 負責準備義大利麵的廚師 (Goroutine)
- 廚師2 = 負責準備沙拉的廚師 (Goroutine)

情境描述：
1. 餐廳老闆同時派兩個廚師去準備不同的菜餚
2. 每個廚師都在自己的工作區域獨立工作
3. 老闆想知道什麼時候所有菜都準備好了，可以開始營業

請觀察這個程式碼，思考會遇到什麼問題？
*/

func main() {
	fmt.Println("=== 沒有 Channel 的情況 ===")
	fmt.Println("餐廳老闆：開始營業準備，派廚師們去準備菜餚...")

	// 老闆同時啟動兩個廚師（啟動兩個 Goroutine）
	go cookDish1() // 廚師1 去準備義大利麵
	go cookDish2() // 廚師2 去準備沙拉

	// 老闆等待一段時間
	time.Sleep(2 * time.Second)
	fmt.Println("老闆：時間到了，但我不知道廚師們是否真的完成了...")
}

func cookDish1() {
	fmt.Println("廚師1：開始準備義大利麵...")
	time.Sleep(1 * time.Second) // 模擬準備時間
	fmt.Println("廚師1：義大利麵完成！")
	// 廚師1 完成了，但...
}

func cookDish2() {
	fmt.Println("廚師2：開始準備沙拉...")
	time.Sleep(800 * time.Millisecond) // 模擬準備時間
	fmt.Println("廚師2：沙拉完成！")
	// 廚師2 完成了，但...
}
