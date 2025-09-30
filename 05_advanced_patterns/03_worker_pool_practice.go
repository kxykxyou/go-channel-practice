package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// === Worker Pool 模式練習 ===
// 情境：線上客服系統 - 處理隨時可能到來的客戶諮詢

func main() {
	fmt.Println("== Worker Pool Pattern Practice ==")

	// TODO: 實作 Worker Pool 模式

	/*
		場景設計：線上客服系統

		需求：
		1. 維護固定數量的客服人員（Workers）
		2. 客戶隨時可能提交諮詢請求
		3. 客服人員持續待命，處理請求
		4. 支援優雅停止服務

		系統架構：
		1. Worker Pool Manager
		   - 啟動固定數量的 worker
		   - 管理 worker 的生命週期

		2. Task Generator
		   - 模擬隨機到來的客戶請求
		   - 每隔隨機時間產生新請求

		3. Workers
		   - 持續等待新任務
		   - 處理完一個任務後繼續等待下一個
		   - 支援優雅停止

		4. Graceful Shutdown
		   - 停止接受新任務
		   - 等待所有進行中的任務完成
		   - 關閉所有 workers

		實作要求：
		1. 使用 3 個 worker（模擬 3 位客服人員）
		2. 模擬 10 個客戶請求隨機到來
		3. 每個請求處理時間 1-3 秒（模擬諮詢時間）
		4. 顯示哪個 worker 處理了哪個請求
		5. 所有請求處理完後優雅停止

		觀察重點：
		- Workers 會重複使用（不像 Fan-out 用完就結束）
		- 同一個 worker 可能處理多個不同的請求
		- 系統可以持續運行，直到主動停止

		提示結構：
		- 使用 context.Context 或 done channel 控制停止
		- 每個 worker 有自己的 ID
		- 任務包含 ID 和內容
	*/

	// 你的實作區域：
	const workerNumber int = 3
	const customerNumber int = 10

	publicRequestCh := make(chan request, 5)
	go timeoutCloseRequestPool(publicRequestCh, 3)

	// 啟動客服
	// 生成pool manager
	workerPMWG := &sync.WaitGroup{}
	workerPM := newWorkerPoolManager(workerNumber, publicRequestCh, 5*time.Second, workerPMWG)

	// 開始接受需求
	go workerPM.StartService()

	// 生成客戶並傳送請求
	clientWG := &sync.WaitGroup{}
	for i := 0; i < customerNumber; i++ {
		client := newClient(i, publicRequestCh, clientWG)
		clientWG.Add(1)
		go client.SendRequest()
		go client.CheckResponse()
	}

	clientWG.Wait()

	fmt.Println("程式結束！")

	// 客戶併發發送請求、確認回應
}
func timeoutCloseRequestPool(ch chan request, afterSecond int) {
	done := time.After(time.Duration(afterSecond) * time.Second)
	<-done
	close(ch)
}

type request struct {
	client_id int
	ch        chan struct{}
}

func newRequest(client_id int, ch chan struct{}) request {
	return request{
		client_id,
		ch,
	}
}

type Client interface {
	SendRequest()
	CheckResponse()
}

type client struct {
	id                int
	publicRequestPool chan request
	wg                *sync.WaitGroup
	privateCh         chan struct{}
}

func newClient(id int, publicRequestPool chan request, wg *sync.WaitGroup) *client {
	return &client{
		id:                id,
		publicRequestPool: publicRequestPool,
		wg:                wg,
		privateCh:         make(chan struct{}),
	}
}

func (c client) SendRequest() {
	req := newRequest(c.id, c.privateCh)
	c.publicRequestPool <- req
	fmt.Printf("client %d 送出請求\n", c.id)
}

func (c client) CheckResponse() {
	<-c.privateCh
	c.wg.Done()
	fmt.Printf("client %d 確認完成請求\n", c.id)
}

type workerPoolManager struct {
	workerNumber         int
	availableWorkerQueue chan worker
	publicRequestPool    chan request
	timeout              time.Duration
	wg                   *sync.WaitGroup
	// worker pool的time out機制
}

func newWorkerPoolManager(
	workerNumber int,
	publicRequestPool chan request,
	timeout time.Duration,
	wg *sync.WaitGroup,
) *workerPoolManager {
	workerQueue := make(chan worker, workerNumber)
	for i := 0; i < workerNumber; i++ {
		workerQueue <- worker{i}
	}
	return &workerPoolManager{
		workerNumber:         workerNumber,
		availableWorkerQueue: workerQueue,
		publicRequestPool:    publicRequestPool,
		timeout:              timeout,
		wg:                   wg,
	}
}

func (w workerPoolManager) StartService() {
	ctx, _ := context.WithTimeout(context.Background(), w.timeout)
	w.wg.Add(1)
	fmt.Println("Worker pm 開始服務！")
	defer fmt.Println("Worker pm 關閉服務！")
	defer w.wg.Done()
	for req := range w.publicRequestPool {
		select {
		case worker := <-w.availableWorkerQueue:
			go w.processRequest(worker, req)
		case <-ctx.Done():
			fmt.Println("Worker pm Timeout!")
			return // 或 break
		}
	}

}

func (w workerPoolManager) processRequest(worker worker, req request) {
	worker.processRequest(req)

	w.availableWorkerQueue <- worker
}

type worker struct {
	id int
}

func newWorker(id int) worker {
	return worker{id}
}

func (w worker) processRequest(req request) {
	fmt.Printf("worker %d 開始處理 %d 顧客需求！\n", w.id, req.client_id)
	time.Sleep(time.Duration(rand.Intn(300)+1) * time.Millisecond)
	req.ch <- struct{}{}
	fmt.Printf("worker %d 處理完成！\n", w.id)
}
