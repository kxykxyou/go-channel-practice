package main

// 單元 3.3：等待 Goroutine 完成 (Wait Pattern)
// ------------------------------------------------------------
// 情境：
// 你是協調員，派出 N 個工人 (goroutines) 執行各自的工作（例如：計算 / 模擬 I/O）。
// 主流程只有在「所有工人都回報完成」後才能彙總並結束。
// 需求重點：不能用 time.Sleep 猜時間；必須精準同步。
// 本練習強調：使用 *單一 unbuffered channel* + "接收 N 次" 形成同步點。
//
// 選擇：
// A. 使用 unbuffered channel：體驗送出方與接收方同步的阻塞特性。
// B. 每個 worker 加上 recover：避免 panic 導致主程式永遠卡住（少一個訊號）。
// C. 完成後將擴充 timeout 版本（留在檔案底部 TODO 區）。
//
// 你需要完成：
// 1. 定義 worker 數量 const workerCount = 5（可調整）
// 2. 建立 done := make(chan struct{})  (unbuffered)
// 3. 啟動 worker：每個 worker：
//      - defer 一個 recover 包裝，確保就算 panic 也會送出一個完成訊號（或記錄錯誤）
//      - 模擬不同耗時（可用 time.Sleep + rand）
//      - (可選) 在 1 個 worker 中刻意觸發 panic 觀察 recover 效果
//      - 正常結束時送出 done <- struct{}{}
// 4. 主 goroutine：for i := 0; i < workerCount; i++ { <-done }
// 5. 全部接收完後列印 "all workers done"
// 6. 不要 close channel（原因：我們知道確切接收次數，不需要 broadcast 終止）
//
// 驗證建議：
// - 執行多次，觀察每次 worker 完成順序不同但最終都正確等待。
// - 刻意註解 recover 看是否卡住（模擬失蹤訊號）。
// - 調整成 buffered channel 對比行為（延伸思考，不寫入正式答案）。
//
// 可能陷阱：
// - 忘記送出訊號 → 主程式阻塞。
// - 想要 close(done) → 其實不需要（多此一舉且易產生 send on closed panic）。
// - 把 len(done) 拿來判斷還剩幾個 → 錯誤、不可靠。
//
// 完成後：請回到教學流程，回答我觀察到的結果與疑問，我再帶你做 timeout 版本。

import (
	"fmt"
	"time"
)

// TODO: 1) 設定 workerCount 常數
const workerCount = 5

// TODO: 2) (可選) 若要觀察 panic + recover，可設定一個索引/機率觸發
const panicIndex = 2 // 例如：第 3 個 worker 故意 panic；若不需要則設為 -1

func main() {

	// TODO: 3) 建立 unbuffered channel done := make(chan struct{})
	done := make(chan struct{})

	// TODO: 4) 啟動 workerCount 個 goroutine
	for i := 0; i < workerCount; i++ {
		hasPanic := i == panicIndex
		go worker(i, done, hasPanic)
	}

	// TODO: 5) 接收 workerCount 次 <-done 形成同步點
	received := 0
	for received < workerCount {
		select {
		case <-done:
			received++
		case <-time.After(2 * time.Second):
			fmt.Println("已經超時")
			return
		}
	}

	// TODO: 6) 印出完成訊息
	fmt.Println("all workers done (base version)")
}

// TODO: 7) 實作 worker 函式：
//   - 參數：id int, done chan struct{}
//   - defer recover 區塊：
//     defer func(){
//     if r := recover(); r != nil {
//     // 可選：fmt.Printf("worker %d recovered: %v\n", id, r)
//     done <- struct{}{}
//     }
//     }()
//   - 可選：若 id == panicIndex 就 panic("boom")
//   - 模擬時間：sleep 隨機 100~500ms
//   - 正常完成送出 done <- struct{}{}
func worker(idx int, done chan struct{}, hasPanic bool) {

	defer func() {
		if err := recover(); err != nil {
			fmt.Println(err)
			done <- struct{}{}
		}
	}()

	fmt.Printf("worker %d 進行 %d 秒的工作\n", idx, idx*2)
	time.Sleep(time.Duration(idx*3) * time.Second)

	if hasPanic {
		panic(fmt.Sprintf("worker %d 發生 panic", idx))
	}

	fmt.Printf("worker %d 完成任務\n", idx)
	done <- struct{}{}

}

// ------------------------------------------------------------
// 延伸：Timeout 版本 (先留空，完成 base 後再回來實作)
// 目標：避免某個 worker 永遠不回報時主程式永久阻塞。
// 方針：
// func waitWithTimeout(done chan struct{}, total int, timeout time.Duration) error {
//     deadline := time.After(timeout)
//     received := 0
//     for received < total {
//         select {
//         case <-done:
//             received++
//         case <-deadline:
//             return fmt.Errorf("timeout: only %d/%d workers finished", received, total)
//         }
//     }
//     return nil
// }
// 實作前不要急，先把 base 版本跑順。
// ------------------------------------------------------------
