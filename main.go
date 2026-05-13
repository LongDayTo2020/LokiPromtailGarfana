package main

import (
	"log/slog"
	"os"
	"time"
)

func main() {
	// 設定預設 logger 為 JSON 格式或文字格式，這裡使用文字格式輸出到 stdout
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	slog.Info("系統啟動成功！")

	// 每秒發送一個 info 到 console
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	// 使用無限迴圈模擬持續運行
	for {
		select {
		case t := <-ticker.C:
			slog.Info("每秒定時紀錄", slog.String("time", t.Format(time.RFC3339)))
		}
	}
}
