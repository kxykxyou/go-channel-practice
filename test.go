package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"sync/atomic"
	"time"
)

// 常數定義
const (
	// Goroutine 數量
	NumFWorkers = 10
	NumGWorkers = 5

	// 時間設定
	InitialDelay    = 1 * time.Second
	BroadcastDelay  = 2 * time.Second
	AutoExitTimeout = 5 * time.Second

	// 狀態值
	StatusWaiting = 0
	StatusReady   = 1
)

// 全域狀態
var (
	// 狀態旗標：0=等待中，1=允許 f 組 goroutine 繼續
	statusF int32
)

// WorkerManager 管理所有 worker 的協調器
type WorkerManager struct {
	condF *sync.Cond
	condG *sync.Cond
	wgF   sync.WaitGroup
}

// NewWorkerManager 創建新的 WorkerManager
func NewWorkerManager() *WorkerManager {
	return &WorkerManager{
		condF: sync.NewCond(&sync.Mutex{}),
		condG: sync.NewCond(&sync.Mutex{}),
	}
}

// StartWorkers 啟動所有 worker goroutines
func (wm *WorkerManager) StartWorkers() {
	fmt.Println("🚀 開始產生 goroutine")

	// 啟動 f 組 workers
	for i := 0; i < NumFWorkers; i++ {
		wm.wgF.Add(1)
		go wm.fWorker(i)
	}

	// 啟動 g 組 workers
	for j := 0; j < NumGWorkers; j++ {
		go wm.gWorker(j, j)
	}
}

// RunWorkflow 執行完整的工作流程
func (wm *WorkerManager) RunWorkflow() {
	// 等待初始延遲
	time.Sleep(InitialDelay)

	// 第一階段：釋放 f 組
	fmt.Println("📢 第一階段：釋放 f 組 workers")
	wm.broadcastF()

	// 等待所有 f 組完成
	fmt.Println("⏳ 等待 f 組 workers 完成...")
	wm.wgF.Wait()

	// 第二階段：釋放 g 組
	fmt.Println("📢 第二階段：釋放 g 組 workers")
	wm.broadcastG()
}

// broadcastF 釋放等待中的 f 組 workers
func (wm *WorkerManager) broadcastF() {
	// 設置狀態為就緒
	atomic.StoreInt32(&statusF, StatusReady)

	// 模擬外部準備時間
	time.Sleep(BroadcastDelay)

	// 廣播喚醒所有等待的 f workers
	wm.condF.L.Lock()
	wm.condF.Broadcast()
	wm.condF.L.Unlock()

	fmt.Printf("✅ 延遲 %v 後廣播 f 組\n", BroadcastDelay)
}

// broadcastG 釋放等待中的 g 組 workers
func (wm *WorkerManager) broadcastG() {
	wm.condG.L.Lock()
	wm.condG.Broadcast()
	wm.condG.L.Unlock()
	fmt.Println("✅ 廣播 g 組")
}

// fWorker f 組 worker：等待 statusF==1 才被廣播喚醒繼續
func (wm *WorkerManager) fWorker(number int) {
	defer wm.wgF.Done()
	start := time.Now()

	wm.condF.L.Lock()
	fmt.Printf("🔵 %d 號 f worker 進入等待\n", number)

	// 等待狀態變為就緒
	for atomic.LoadInt32(&statusF) != StatusReady {
		wm.condF.Wait()
	}
	wm.condF.L.Unlock()

	elapsed := time.Since(start).Truncate(time.Millisecond)
	fmt.Printf("✅ %d 號 f worker 被釋放，耗時 %v\n", number, elapsed)
}

// gWorker g 組 worker：等待第二階段廣播後執行睡眠邏輯
func (wm *WorkerManager) gWorker(number int, sleepSec int) {
	start := time.Now()

	wm.condG.L.Lock()
	fmt.Printf("🟡 %d 號 g worker 進入等待\n", number)
	wm.condG.Wait()
	wm.condG.L.Unlock()

	fmt.Printf("🟡 %d 號 g worker 被釋放，睡眠 %d 秒\n", number, sleepSec)
	time.Sleep(time.Duration(sleepSec) * time.Second)

	elapsed := time.Since(start).Truncate(time.Millisecond)
	fmt.Printf("✅ %d 號 g worker 完成，總耗時 %v\n", number, elapsed)
}

// setupGracefulShutdown 設置優雅關閉
func setupGracefulShutdown() context.Context {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)

	// 確保在程式結束時停止信號監聽
	go func() {
		<-ctx.Done()
		stop()
	}()

	return ctx
}

// waitForShutdown 等待關閉信號
func waitForShutdown(ctx context.Context) {
	fmt.Printf("⏰ 按 Ctrl+C 結束 (或 %v 後自動結束)...\n", AutoExitTimeout)

	select {
	case <-ctx.Done():
		fmt.Println("🛑 收到中斷訊號，結束程式")
	case <-time.After(AutoExitTimeout):
		fmt.Println("⏰ 自動結束")
	}
}

func main() {
	// 設置優雅關閉
	ctx := setupGracefulShutdown()

	// 創建並運行 worker manager
	manager := NewWorkerManager()
	manager.StartWorkers()
	manager.RunWorkflow()

	// 等待關閉信號
	waitForShutdown(ctx)

	fmt.Println("👋 程式結束")
}

// ============================================================================
// 替代實現：使用 Channel 的版本
// ============================================================================

// ChannelWorkerManager 使用 channel 的 worker 管理器
type ChannelWorkerManager struct {
	startF chan struct{}
	startG chan struct{}
	wgF    sync.WaitGroup
}

// NewChannelWorkerManager 創建基於 channel 的 worker 管理器
func NewChannelWorkerManager() *ChannelWorkerManager {
	return &ChannelWorkerManager{
		startF: make(chan struct{}),
		startG: make(chan struct{}),
	}
}

// StartChannelWorkers 啟動基於 channel 的 workers
func (cwm *ChannelWorkerManager) StartChannelWorkers() {
	fmt.Println("🚀 開始產生 channel-based goroutine")

	// 啟動 f 組 workers
	for i := 0; i < NumFWorkers; i++ {
		cwm.wgF.Add(1)
		go cwm.fChannelWorker(i)
	}

	// 啟動 g 組 workers
	for j := 0; j < NumGWorkers; j++ {
		go cwm.gChannelWorker(j, j)
	}
}

// RunChannelWorkflow 執行基於 channel 的工作流程
func (cwm *ChannelWorkerManager) RunChannelWorkflow() {
	// 等待初始延遲
	time.Sleep(InitialDelay)

	// 第一階段：釋放 f 組
	fmt.Println("📢 第一階段：釋放 f 組 workers (channel)")
	time.Sleep(BroadcastDelay)
	close(cwm.startF)

	// 等待所有 f 組完成
	fmt.Println("⏳ 等待 f 組 workers 完成...")
	cwm.wgF.Wait()

	// 第二階段：釋放 g 組
	fmt.Println("📢 第二階段：釋放 g 組 workers (channel)")
	close(cwm.startG)
}

// fChannelWorker 基於 channel 的 f worker
func (cwm *ChannelWorkerManager) fChannelWorker(number int) {
	defer cwm.wgF.Done()
	start := time.Now()

	fmt.Printf("🔵 %d 號 f channel worker 進入等待\n", number)
	<-cwm.startF // 等待第一階段信號

	elapsed := time.Since(start).Truncate(time.Millisecond)
	fmt.Printf("✅ %d 號 f channel worker 被釋放，耗時 %v\n", number, elapsed)
}

// gChannelWorker 基於 channel 的 g worker
func (cwm *ChannelWorkerManager) gChannelWorker(number int, sleepSec int) {
	start := time.Now()

	fmt.Printf("🟡 %d 號 g channel worker 進入等待\n", number)
	<-cwm.startG // 等待第二階段信號

	fmt.Printf("🟡 %d 號 g channel worker 被釋放，睡眠 %d 秒\n", number, sleepSec)
	time.Sleep(time.Duration(sleepSec) * time.Second)

	elapsed := time.Since(start).Truncate(time.Millisecond)
	fmt.Printf("✅ %d 號 g channel worker 完成，總耗時 %v\n", number, elapsed)
}

// 使用範例（註解掉，避免與主流程衝突）
/*
func mainChannelVersion() {
	ctx := setupGracefulShutdown()

	manager := NewChannelWorkerManager()
	manager.StartChannelWorkers()
	manager.RunChannelWorkflow()

	waitForShutdown(ctx)
	fmt.Println("👋 Channel 版本程式結束")
}
*/
