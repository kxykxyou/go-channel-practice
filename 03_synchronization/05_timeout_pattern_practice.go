package main

// 單元 3.5：超時處理 (Timeout Pattern)
// ------------------------------------------------------------
// 本單元聚焦：使用 select + time.After 建立『在期限內等待結果，否則回報超時』的模式。
// 延伸再談：context.WithTimeout / context.WithCancel 組合；本檔先不加入 context。
//
// 情境設定：
// 你派出多個 worker 執行外部呼叫（可能成功、可能卡住）。主流程希望：
// - 在總時限內收集盡可能多的結果
// - 到達期限就停止等待並回傳『已完成結果 + 未完成數量』
// - 不因個別 worker 的無限延遲而永遠阻塞
//
// 這個練習會分成兩階段：
// Phase 1: 等待單一 worker（50% 機率不回應）→ 使用 select + time.After
// Phase 2: 等待多個 worker（部分不回應）→ 聚合：已完成結果 / 超時數量
//
// 為什麼不能把 time.After 放在迴圈內當『總超時』？
// 因為每次迴圈重新建立 timer，期限被不斷延後，導致實際“永不超時”或變成『每一輪的局部超時』。
// 正確做法：在迴圈外建立一次 overallDeadline := time.After(totalTimeout)
//
// ------------------------------------------------------------
// TODO 你要完成的步驟（Phase 1）：
// 1. 建立一個 worker（可能隨機選擇：要不要送出結果；或睡超過 timeout 模擬卡住）
// 2. 在 main 中：
//      resultCh := make(chan int)
//      go worker(resultCh)
//      select {
//          case v := <-resultCh: fmt.Printf("got result %d\n", v)
//          case <-time.After(singleTimeout): fmt.Println("timeout (single)")
//      }
// 3. 跑多次觀察：有時成功、有時超時。
//
// Phase 2 聚合版本：
// 1. 常數 total = 8, overallTimeout = 500 * time.Millisecond
// 2. 每個 worker：
//      - 50% 會在 100~250ms 回傳一個 int（id 或隨機值）
//      - 50% 會 Sleep 超過 overallTimeout（模擬卡住）
// 3. main：
//      - 建立 resultCh := make(chan WorkerResult)
//      - 啟動 total 個 worker
//      - 使用：
//          deadline := time.After(overallTimeout)
//          for received < total {
//              select {
//              case r := <-resultCh: 累積; received++
//              case <-deadline: 標記超時並跳出迴圈
//              }
//          }
//      - 計算未完成數 = total - received（或 total - len(results)）
//      - 印出：成功數 / 未完成數 / 結果列表
// 4. 不需要 close resultCh（因為我們知道最多會讀 total 次或超時提前跳出）。
//
// 進階（可之後再做，先保留註解）：
// - 使用 context.WithTimeout 取代 time.After，並讓 worker 支援取消（select <-ctx.Done()）。
// - Rolling timeout：每次等待每個事件有限時間，而非總體期限（語意不同）。
// - 封裝成通用函式：WaitWithTimeout(expect int, collect <-chan T, d time.Duration) (results []T, incomplete int)
//
// 驗證建議：
// - Phase 1：連跑數次，統計成功 vs 超時比例。
// - Phase 2：多印幾次，確認『成功數量』波動且不會卡住。
// - 將 overallTimeout 拉長（例如 2 秒）觀察成功率上升。
// - 將 worker 全部改為準時送出 → incomplete 應為 0。
// - 故意把 deadline 放迴圈內 → 觀察超時幾乎不觸發（加深理解）。
//
// 反思問題（完成後回答）：
// - 什麼情況需要 total timeout vs per-item timeout？
// - 如何避免大量建立 time.After 造成 GC 壓力？（提示：time.NewTimer / timer.Reset）
// - 為何不建議用 len(channel) 判斷剩餘未完成？
//
// ------------------------------------------------------------

import (
	"context"
	"fmt"
	"math/rand"
	"time"
)

// TODO: 調整這些參數觀察行為
const singleTimeout = 150 * time.Millisecond
const totalWorkers = 8
const overallTimeout = 1000 * time.Millisecond

// WorkerResult 用於 Phase 2 聚合回傳
type WorkerResult struct {
	ID    int
	Value int
	Err   error // 本練習暫不產生 Err，可留作擴充（例如：逾時 vs 業務錯誤）
}

// Phase 1: 單一 worker（可能回傳 / 可能卡住）
// TODO: 完成此函式邏輯：
// - 隨機布林：若 true → sleep 50~120ms 後送出 id
// - 若 false → sleep 超過 singleTimeout（例如 300ms）不送出（或根本不送出）
func maybeRespond(ch chan<- int) {
	b := rand.Intn(2) == 1
	if b {
		time.Sleep(100 * time.Millisecond)
		ch <- 1
	} else {
		time.Sleep(800 * time.Millisecond)
	}
}

// Phase 2: 多 worker 聚合
// TODO: 完成：有的 worker 在期限內送出，有的故意拖延
func workerT(id int, out chan<- WorkerResult) {
	// TODO: 50% 送出：sleep 隨機 100~250ms → out <- WorkerResult{ID: id, Value: id}
	// TODO: 50% 拖延：sleep 800ms（超過 overallTimeout）不送出或（可選）直接 return
	b := rand.Intn(2) == 1
	if b {
		time.Sleep(100 * time.Millisecond)
		out <- WorkerResult{ID: id}
	} else {
		time.Sleep(800 * time.Millisecond)
	}
}

func main() {
	fmt.Println("== Timeout Pattern Practice ==")

	// ---------------- Phase 1 ----------------
	// TODO: 1) 呼叫 maybeRespond，使用 select + time.After(singleTimeout)
	resultCh := make(chan int)
	go maybeRespond(resultCh)
	select {
	case v := <-resultCh:
		fmt.Println("Phase1: got result", v)
	case <-time.After(singleTimeout):
		fmt.Println("Phase1: timeout")
	}

	// ---------------- Phase 2 ----------------
	// TODO: 2) 同步等待多個 worker 但整體總時限 overallTimeout
	out := make(chan WorkerResult)
	for i := 0; i < totalWorkers; i++ {
		go workerT(i, out)
	}
	// deadline := time.WithT(overallTimeout)
	ctx, _ := context.WithTimeout(context.Background(), overallTimeout)
	var results []WorkerResult
	received := 0

	done := false
	for !done {
		select {
		case r := <-out:
			results = append(results, r)
			received++
			if received >= totalWorkers {
				done = true
			}
		case <-ctx.Done():
			done = true
		}
	}
	incomplete := totalWorkers - len(results)
	fmt.Printf("Phase2: got %d results, incomplete=%d\n", len(results), incomplete)
	fmt.Println(results)

	// TODO: 實作完成後：
	// 1. 嘗試把 deadline := time.After(...) 放進 for 中比較差異
	// 2. 增加一個版本使用 context.WithTimeout（可在新版檔案或下方擴充）
}

// ------------------------------------------------------------
// 延伸：包裝成函式（可自行新增檔案或在此下方嘗試）
// func WaitAllWithTimeout(expect int, ch <-chan T, d time.Duration) (results []T, incomplete int) {...}
// ------------------------------------------------------------
