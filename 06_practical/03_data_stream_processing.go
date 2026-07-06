package main

import (
	"context"
	"fmt"
	"math/rand"
	"sync"
	"time"
)

// 資料項目
type DataItem struct {
	ID        int
	Value     float64
	Timestamp time.Time
	Category  string
}

// 處理階段結果
type ProcessedItem struct {
	ID               int
	OriginalValue    float64
	TransformedValue float64
	ProcessingTime   time.Duration
	Timestamp        time.Time
}

// 管道統計
type PipelineStats struct {
	Mu                  *sync.Mutex
	ItemsGenerated      int
	ItemsProcessed      int
	ItemsFiltered       int
	TotalProcessingTime time.Duration
	StartTime           time.Time
}

func (s *PipelineStats) AddProcessed(processingTime time.Duration) {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.ItemsProcessed++
	s.TotalProcessingTime += processingTime
}

func (s *PipelineStats) AddFiltered() {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.ItemsFiltered++
}

func (s *PipelineStats) AddGenerated() {
	s.Mu.Lock()
	defer s.Mu.Unlock()
	s.ItemsGenerated++
}

func main() {
	fmt.Println("=== 資料流處理實戰 ===")

	// 處理參數 - 大量資料模擬
	totalItems := 10000                    // 模擬1萬筆資料
	generationRate := 1 * time.Millisecond // 每1ms產生一個資料 (高頻)
	timeout := 60 * time.Second

	stats := &PipelineStats{
		Mu:        &sync.Mutex{},
		StartTime: time.Now(),
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	// TODO: 步驟 1 - 創建 Pipeline Channels
	// dataChan: 原始資料流
	// filteredChan: 過濾後的資料
	// transformedChan: 轉換後的資料
	// aggregatedChan: 聚合後的結果
	dataChan := make(chan DataItem, totalItems)
	filteredChan := make(chan DataItem, 100)
	transformedChan :=

		// TODO: 步驟 2 - 啟動資料生成器
		// go dataGenerator(ctx, dataChan, totalItems, generationRate, stats)

		// TODO: 步驟 3 - 啟動處理管道
		// Stage 1: 資料過濾器
		// go dataFilter(ctx, dataChan, filteredChan)

		// Stage 2: 資料轉換器
		// go dataTransformer(ctx, filteredChan, transformedChan, stats)

		// Stage 3: 資料聚合器
		// go dataAggregator(ctx, transformedChan, aggregatedChan)

		// TODO: 步驟 4 - 啟動結果收集器
		// go resultCollector(ctx, aggregatedChan, stats)

		// TODO: 步驟 5 - 監控和報告
		// go monitorProgress(ctx, stats)

		// TODO: 步驟 6 - 等待完成
		// 等待所有處理完成或超時

		fmt.Println("資料流處理完成！")
}

// dataGenerator 生成資料流
func dataGenerator(
	ctx context.Context,
	dataChan chan<- DataItem,
	totalItems int,
	rate time.Duration,
	stats *PipelineStats,
) {
	defer close(dataChan)

	fmt.Println("🏭 開始生成資料流...")

	categories := []string{"A", "B", "C", "D"}
	ticker := time.NewTicker(rate)
	defer ticker.Stop()

	// TODO: 實現資料生成邏輯
	// 1. 按指定速率生成資料
	// 2. 隨機產生不同類型的資料
	// 3. 檢查 context 取消
	// 4. 更新統計

	for i := 0; i < totalItems; i++ {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			item := DataItem{
				ID:        i,
				Value:     rand.Float64() * 100,
				Timestamp: time.Now(),
				Category:  categories[rand.Intn(len(categories))],
			}

			// TODO: 發送資料到 channel
			dataChan <- item

			// TODO: 更新統計
			stats.AddGenerated()
		}
	}
}

// dataFilter 過濾資料
func dataFilter(
	ctx context.Context,
	inputChan <-chan DataItem,
	outputChan chan<- DataItem,
	stats *PipelineStats,
) {
	defer close(outputChan)

	fmt.Println("🔍 啟動資料過濾器...")

	// TODO: 實現過濾邏輯
	// 1. 接收原始資料
	// 2. 應用過濾規則（例如：Value > 50）
	// 3. 發送符合條件的資料
	// 4. 處理 context 取消

	for {
		select {
		case <-ctx.Done():
			return
		case item, ok := <-inputChan:
			if !ok {
				return
			}

			// TODO: 實現過濾條件
			// 過濾條件：Value > 50 且 Category 不是 "D"
			if item.Category != "D" && item.Value > 50 {
				outputChan <- item
			}

			stats.AddFiltered()

		}
	}
}

// dataTransformer 轉換資料
func dataTransformer(
	ctx context.Context,
	inputChan <-chan DataItem,
	outputChan chan<- ProcessedItem,
	stats *PipelineStats,
) {
	defer close(outputChan)

	fmt.Println("🔄 啟動資料轉換器...")

	// TODO: 實現轉換邏輯
	// 1. 接收過濾後的資料
	// 2. 執行數學變換（例如：平方根、對數）
	// 3. 模擬處理時間
	// 4. 發送轉換後的資料

	for {
		select {
		case <-ctx.Done():
			return
		case item, ok := <-inputChan:
			if !ok {
				return
			}

			startTime := time.Now()

			// TODO: 實現資料轉換
			// 變換：計算平方根並添加隨機延遲

			time.Sleep(time.Duration(rand.Intn(100)+1) * time.Millisecond)

			processingTime := time.Since(startTime)

			processedItem := ProcessedItem{
				ID:               item.ID,
				OriginalValue:    item.Value,
				TransformedValue: item.Value * item.Value,
				ProcessingTime:   processingTime,
				Timestamp:        time.Now(),
			}

			outputChan <- processedItem

			stats.AddProcessed(processingTime)
		}
	}
}

// dataAggregator 聚合資料
func dataAggregator(
	ctx context.Context,
	inputChan <-chan ProcessedItem,
	outputChan chan<- map[string]interface{},
) {
	defer close(outputChan)

	fmt.Println("📊 啟動資料聚合器...")

	// 聚合狀態
	var (
		count     = 0
		sum       = 0.0
		batchSize = 10
		batch     = make([]ProcessedItem, 0, batchSize)
	)

	// TODO: 實現聚合邏輯
	// 1. 收集一批資料（例如每10個）
	// 2. 計算統計數據（平均值、最大值、最小值）
	// 3. 發送聚合結果
	// 4. 處理剩餘資料

	for {
		select {
		case <-ctx.Done():
			// TODO: 處理剩餘的 batch
			return
		case item, ok := <-inputChan:
			if !ok {
				// TODO: 處理最後的 batch
				return
			}

			// TODO: 收集資料到 batch
			// TODO: 當 batch 滿時進行聚合
		}
	}
}

// resultCollector 收集最終結果
func resultCollector(
	ctx context.Context,
	resultChan <-chan map[string]interface{},
	stats *PipelineStats,
) {
	fmt.Println("📝 啟動結果收集器...")

	resultCount := 0

	// TODO: 實現結果收集
	// 1. 接收聚合結果
	// 2. 格式化輸出
	// 3. 更新最終統計

	for {
		select {
		case <-ctx.Done():
			fmt.Printf("收集器超時，共收集 %d 個結果\n", resultCount)
			return
		case result, ok := <-resultChan:
			if !ok {
				fmt.Printf("結果收集完成，共 %d 個聚合結果\n", resultCount)
				return
			}

			resultCount++

			// TODO: 格式化並顯示結果
			fmt.Printf("📊 聚合結果 #%d: %+v\n", resultCount, result)
		}
	}
}

// monitorProgress 監控處理進度
func monitorProgress(ctx context.Context, stats *PipelineStats) {
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	fmt.Println("📈 啟動進度監控...")

	// TODO: 實現進度監控
	// 1. 定期顯示處理進度
	// 2. 計算處理速率
	// 3. 顯示統計資訊

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// TODO: 顯示當前統計
			elapsed := time.Since(stats.StartTime)

			stats.Mu.Lock()
			generated := stats.ItemsGenerated
			processed := stats.ItemsProcessed
			filtered := stats.ItemsFiltered
			stats.Mu.Unlock()

			fmt.Printf("⏱️  進度報告: 生成=%d, 處理=%d, 過濾=%d, 耗時=%v\n",
				generated, processed, filtered, elapsed.Round(time.Second))
		}
	}
}

// 預期功能：
// 1. 連續生成資料流
// 2. 多階段資料處理管道
// 3. 背壓處理（當下游處理較慢時）
// 4. 即時監控和統計
// 5. 優雅的關閉處理

// 學習重點：
// 1. Pipeline 模式的實戰應用
// 2. 資料流的背壓處理
// 3. 多階段資料轉換
// 4. 批次聚合處理
// 5. 即時監控和統計

// 測試方式：
// go run 03_data_stream_processing.go
