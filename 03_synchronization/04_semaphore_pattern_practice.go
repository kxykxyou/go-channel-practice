package main

// 單元 3.4：信號量模式 (Semaphore Pattern)
// ------------------------------------------------------------
// 核心觀念：使用『有緩衝 Channel (容量 = 並發上限)』來限制同時活躍的 goroutine 數量，
// 達到保護資源（CPU / IO / 外部服務）或壓力平衡的目的。
//
// 情境設定：
// 你要處理 30 份壓縮任務（假裝是壓縮大檔案），每個任務耗時不同。
// 如果全部同時開 goroutine，可能造成系統 IO 壓力過大。
// 需求：限制同時最多 5 個任務在『執行中』，其餘排隊等待有空位。
//
// 關鍵語意對比：
// - WaitGroup：告訴你「什麼時候全部完成」。
// - Semaphore（channel 容量）：保證「同一瞬間最多幾個在跑」。
//
// 模式公式：
// acquire: sem <- struct{}{}   // 可能阻塞，直到有空位
// do work ...
// release: <-sem               // 必須保證釋放（建議用 defer）
//
// TODO 任務：
// 1. 定義 totalTasks, concurrencyLimit 常數
// 2. 建立 sem := make(chan struct{}, concurrencyLimit)
// 3. 建立 WaitGroup（或自行計數 channel）追蹤全部任務完成
// 4. 迴圈派發任務：對每個任務：
//      sem <- struct{}{}              // acquire
//      wg.Add(1)
//      go func(taskID int){
//          defer wg.Done()
//          defer func(){ <-sem }()    // release
//          // (可選) 追蹤目前同時活躍數量（使用 atomic / 一個監控 channel）
//          // 模擬耗時 (time.Sleep + 隨機 100~600ms)
//          // 印出：開始 / 結束 / 當前並發數
//      }(i)
// 5. 等待所有任務完成後印出『all tasks processed』
// 6. 不要 close sem（因為它不是 broadcast 終止語意，只是容量控制）
//
// 進階延伸（先不要實作，放在最下方 TODO 區域）：
// - 超時 acquire：select { case sem <- struct{}{}: ... case <-time.After(x): ... }
// - 可取消 acquire：select { case sem <- struct{}{}: ... case <-ctx.Done(): ... }
// - 動態調整並發：用另一個控制 goroutine 注入 token（較複雜）
// - 與 Worker Pool 差異：Pool 維持固定工人數；Semaphore 是任務自己決定要不要啟 goroutine，只限制上限。
//
// 可能陷阱：
// - 忘記釋放：造成永遠卡住（token 泄漏）。
// - 釋放寫在多路徑中少一條（改成 defer 避免）。
// - busy loop 嘗試 len(sem) < limit 再送：不需要，直接送即可自動阻塞。
// - 誤以為需要 close：不需要，所有工作完成後程式自然結束。
//
// 驗證建議：
// - 加一個 atomic.Int32 記錄目前活躍數，並紀錄最大峰值，確保 ≤ concurrencyLimit。
// - 把 concurrencyLimit 改成 1：觀察是否序列化。
// - 改成 >= totalTasks：觀察是否退化成無限制。
// - 刻意移除釋放：觀察卡住位置（教學用途）。
//
// 請先自行依 TODO 補完程式；完成後回報：
// A. 目前最大同時並發數是多少？
// B. 將限制改為 1 / 改為 totalTasks 有何行為差異？
// C. 刻意移除一個釋放後的現象描述。
//
// 完成後我會帶你進入 3.5 Timeout Pattern，並整合前面 wait 及 semaphore 的概念。

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
	// "sync"       // TODO: 取消註解使用 WaitGroup
	// "math/rand"  // TODO: 隨機模擬耗時
	// "sync/atomic" // TODO: 追蹤當前並發數（可選）
)

// TODO: 1) 定義任務總數與並發上限
const totalTasks = 30
const concurrencyLimit = 5

func main() {
	fmt.Println("Semaphore pattern practice - skeleton")

	// TODO: 2) 建立信號量 channel
	sem := make(chan struct{}, concurrencyLimit)
	currentCh := make(chan int32, totalTasks)

	// TODO: 3) 建立 WaitGroup
	wg := &sync.WaitGroup{}

	// TODO: (可選) 追蹤目前活躍數與最大值
	var current atomic.Int32
	var peak atomic.Int32

	// TODO: 4) 派發任務 for i := 0; i < totalTasks; i++ { ... }
	// - acquire sem
	// - wg.Add(1)
	// - go func(id int){ defer wg.Done(); defer func(){ <-sem }(); ... }(i)
	for i := 0; i < totalTasks; i++ {
		sem <- struct{}{}

		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			defer func() { <-sem }()
			defer current.Add(-1)
			defer func() { currentCh <- current.Load() }()

			current.Add(1)
			if current.Load() > peak.Load() {
				peak.Store(current.Load())
			}
			time.Sleep(200 * time.Millisecond)
			fmt.Printf("%d worker 完成工作\n", id)
		}(i)

		defer fmt.Printf("loop idx: %d, current: %d\n", i, current.Load())
	}

	// TODO: 5) 等待全部完成 wg.Wait()
	wg.Wait()

	// TODO: 6) 印結果（包含可選 peak）
	fmt.Println("all tasks processed. peak concurrency:", peak.Load())
	// fmt.Println("all tasks processed")
	fmt.Printf("最後的current: %d\n", current.Load())
	defer func() {
		for {
			select {
			case c := <-currentCh:
				fmt.Printf("current %d\n", c)
			default:
				close(currentCh)
				return
			}
		}
	}()
}

// ------------------------------------------------------------
// 延伸練習（完成基本版後再做）：
// 1) 加入 acquire 超時：若等待超過 200ms 仍無法取得 token，放棄該任務（印出 skipped）。
// 2) 加入 context 取消：主程式 1 秒後取消，觀察已在執行者會繼續，等待中的直接放棄。
// 3) 動態調整：在背景 goroutine 1 秒後把 concurrencyLimit 從 5 調到 8（需用另一種結構，不在此檔實作）。
// ------------------------------------------------------------
