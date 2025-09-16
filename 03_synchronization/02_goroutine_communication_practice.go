package main

import (
	"fmt"
	"time"
)

/*
=== 練習任務：Goroutine 間通訊 ===

情境說明：
餐廳廚房中的協作流程：
- 廚師A 準備食材
- 廚師B 接收食材並烹飪
- 廚師C 接收烹飪好的菜餚並裝盤
- 使用 Channel 在廚師間傳遞資料

角色設定：
- 主程式 = 餐廳老闆（協調整個流程）
- Goroutine A = 廚師A（準備食材）
- Goroutine B = 廚師B（烹飪）
- Goroutine C = 廚師C（裝盤）

=== 中文 Pseudo Code ===
1. 建立兩個 Channel：食材 Channel 和菜餚 Channel
2. 啟動廚師A，發送食材到食材 Channel
3. 啟動廚師B，從食材 Channel 接收食材，發送菜餚到菜餚 Channel
4. 啟動廚師C，從菜餚 Channel 接收菜餚並裝盤
5. 等待所有廚師完成

=== 實作指引 ===
請在下面的 TODO 區域完成程式碼：

*/

func main() {
	fmt.Println("=== Goroutine 間通訊練習 ===")
	fmt.Println("餐廳老闆：開始協調廚房工作流程...")

	// TODO: 1. 建立兩個 Channel
	// 食材 Channel：用於廚師A 向廚師B 傳送食材
	// 菜餚 Channel：用於廚師B 向廚師C 傳送菜餚
	// 提示：使用 make(chan string)
	ingredientChannel := make(chan string)
	dishChannel := make(chan string)

	done := make(chan struct{})

	// TODO: 2. 啟動廚師A（準備食材）
	// 提示：使用 go 關鍵字
	go chefA(ingredientChannel)

	// TODO: 3. 啟動廚師B（烹飪）
	// 提示：使用 go 關鍵字
	go chefB(ingredientChannel, dishChannel)

	// TODO: 4. 啟動廚師C（裝盤）
	// 提示：使用 go 關鍵字
	go chefC(dishChannel, done)

	<-done

	// TODO: 5. 等待所有廚師完成
	// 提示：使用 time.Sleep 等待足夠時間

	fmt.Println("老闆：整個工作流程完成！")
}

// TODO: 6. 建立廚師A函數（準備食材）
// 函數名稱：chefA
// 參數：chan string（發送食材的 Channel）
// 功能：
//   - 印出 "廚師A：開始準備食材..."
//   - 等待 1 秒
//   - 印出 "廚師A：食材準備完成！"
//   - 發送 "新鮮食材" 到 Channel
//   - 印出 "廚師A：已將食材傳送給廚師B"
//
// 提示：使用 time.Sleep(1 * time.Second)
// 提示：使用 channel <- "新鮮食材"
func chefA(ch chan<- string) {
	fmt.Println("廚師A：開始準備食材...")
	time.Sleep(1 * time.Second)

	fmt.Println("廚師A：食材準備完成！")
	ch <- "新鮮食材"

	fmt.Println("廚師A：已將食材傳送給廚師B")
}

// TODO: 7. 建立廚師B函數（烹飪）
// 函數名稱：chefB
// 參數：chan string（接收食材的 Channel）, chan string（發送菜餚的 Channel）
// 功能：
//   - 印出 "廚師B：等待食材..."
//   - 從食材 Channel 接收食材
//   - 印出 "廚師B：收到食材，開始烹飪..."
//   - 等待 2 秒
//   - 印出 "廚師B：烹飪完成！"
//   - 發送 "美味菜餚" 到菜餚 Channel
//   - 印出 "廚師B：已將菜餚傳送給廚師C"
// 提示：使用 ingredients := <-ingredientChannel
// 提示：使用 time.Sleep(2 * time.Second)
// 提示：使用 dishChannel <- "美味菜餚"

func chefB(ingredientChannel <-chan string, dishChannel chan<- string) {
	fmt.Println("廚師B：等待食材...")

	ingredients := <-ingredientChannel
	fmt.Printf("廚師B：收到食材 %s，開始烹飪...\n", ingredients)

	time.Sleep(2 * time.Second)

	fmt.Println("廚師B：烹飪完成！")

	dishChannel <- "美味菜餚"
	fmt.Println("廚師B：已將食材傳送給廚師C")
}

// TODO: 8. 建立廚師C函數（裝盤）
// 函數名稱：chefC
// 參數：chan string（接收菜餚的 Channel）
// 功能：
//   - 印出 "廚師C：等待菜餚..."
//   - 從菜餚 Channel 接收菜餚
//   - 印出 "廚師C：收到菜餚，開始裝盤..."
//   - 等待 1 秒
//   - 印出 "廚師C：裝盤完成！"
//
// 提示：使用 dish := <-dishChannel
// 提示：使用 time.Sleep(1 * time.Second)
func chefC(dishChannel <-chan string, done chan<- struct{}) {
	fmt.Println("廚師C：等待菜餚...")

	dish := <-dishChannel
	fmt.Printf("廚師C：收到菜餚 %s，開始裝盤...\n", dish)

	time.Sleep(1 * time.Second)

	fmt.Println("廚師C：裝盤完成！")

	close(done)
}
