package main

import (
	"fmt"
	"strings"
)

// === Pipeline 模式練習 ===
// 情境：數據處理工廠 - 原始數據 → 清理 → 轉換 → 驗證 → 輸出

func main() {
	fmt.Println("== Pipeline Pattern Practice ==")

	// 模擬原始數據
	rawData := []string{
		"  user001@email.com  ",
		"  USER002@EMAIL.COM  ",
		"  user003@invalid  ",
		"  user004@test.org  ",
		"  INVALID_EMAIL  ",
		"  user005@company.co.uk  ",
	}

	// TODO: 建立 Pipeline 的各個階段

	/*
		Pipeline 階段設計：

		1. 數據源 (Source)
		   - 將原始數據發送到第一個 channel

		2. 清理階段 (Clean)
		   - 移除前後空白字符
		   - 轉換為小寫

		3. 驗證階段 (Validate)
		   - 檢查是否包含 "@" 符號
		   - 檢查是否包含 "." 符號

		4. 格式化階段 (Format)
		   - 為有效的 email 加上前綴 "VALID: "
		   - 為無效的 email 加上前綴 "INVALID: "

		5. 輸出階段 (Output)
		   - 印出最終結果

		實作要求：
		- 每個階段都要在獨立的 goroutine 中運行
		- 使用 channel 連接各個階段
		- 主程式只負責啟動 pipeline 和收集結果
		- 處理完所有數據後優雅地關閉 pipeline

		思考問題：
		1. 如何設計 channel 的傳遞？
		2. 如何通知下游沒有更多數據了？
		3. 如何確保所有 goroutine 都完成工作？
	*/

	// 你的實作區域：
	// 提示：你可以定義各個處理函數，然後用 goroutine 和 channel 連接它們
	rawCh := make(chan string)
	cleanCh := make(chan string)
	formatCh := make(chan string)
	outputCh := make(chan string)

	go transferRawDataOperator(rawCh, rawData)
	go cleanRawDataOperator(rawCh, cleanCh)
	go formatDataOperator(cleanCh, formatCh)
	go outputDataOperator(formatCh, outputCh)

	for data := range outputCh {
		fmt.Println(data)
	}

	fmt.Println("\nPipeline 處理完成！")
}

func transferRawDataOperator(rawCh chan<- string, rawData []string) {
	for i := 0; i < len(rawData); i++ {
		rawCh <- rawData[i]
	}
	fmt.Println("已經傳送 全部 raw data至clean中")
	close(rawCh)
}

func cleanRawDataOperator(rawCh <-chan string, cleanCh chan<- string) {
	for data := range rawCh {
		cleanCh <- strings.TrimSpace(data)
	}
	fmt.Println("已經clean 全部 raw data")
	close(cleanCh)
}

func formatDataOperator(cleanCh <-chan string, formatCh chan<- string) {
	// 	   - 檢查是否包含 "@" 符號
	//    - 檢查是否包含 "." 符號
	for data := range cleanCh {
		if strings.Contains(data, "@") && strings.Contains(data, ".") {
			formatCh <- "VALID: " + data
		} else {
			formatCh <- "INVALID: " + data
		}
	}
	fmt.Println("已經format 全部 raw data")
	close(formatCh)
}

func outputDataOperator(formatCh <-chan string, outputCh chan<- string) {
	for data := range formatCh {
		outputCh <- data
	}
	fmt.Println("已經format 全部 raw data")
	close(outputCh)
}
