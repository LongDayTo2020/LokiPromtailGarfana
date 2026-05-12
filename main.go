package main

import (
	"log/slog"
	"time"

	"github.com/grafana/loki-client-go/loki"
	"github.com/prometheus/common/model"
	slogloki "github.com/samber/slog-loki/v3"
)

func main() {
	// 1. 設定 Loki 的連線位置
	config, _ := loki.NewDefaultConfig("http://localhost:3100/loki/api/v1/push")
	config.TenantID = "xyz"
	client, _ := loki.New(config)

	// 2. 建立 Loki Handler
	// 3. 設定全域標籤 (Labels)
	logger := slog.New(
		slogloki.Option{
			Level:  slog.LevelDebug,
			Client: client,
			Converter: func(addSource bool, replaceAttr func(groups []string, a slog.Attr) slog.Attr, loggerAttr []slog.Attr, groups []string, record *slog.Record) model.LabelSet {
				// 將時間格式化為屬性
				timeAttr := slog.String("time", record.Time.Format("2006-01-02 15:04:05"))
				if replaceAttr != nil {
					timeAttr = replaceAttr(groups, timeAttr)
				}
				if timeAttr.Key != "" {
					record.AddAttrs(timeAttr)
				}
				return slogloki.DefaultConverter(addSource, replaceAttr, loggerAttr, groups, record)
			},
			AddSource:                 true,
			HandleRecordsWithMetadata: true}.NewLokiHandler())
	logger = logger.
		With("app", "slog.loki.example").
		With("environment", "dev").
		With("release", "v1.0.0")

	// 設定為全域預設 Logger
	slog.SetDefault(logger)

	// 4. 開始寫入測試 Log
	slog.Info("系統啟動成功！", slog.String("version", "1.0.0"))

	slog.Warn("警告：記憶體使用率偏高", slog.Int("memory_usage", 85))

	slog.Error("發生嚴重的 Panic 錯誤", slog.String("error_detail", "nil pointer dereference"))

	// 小提醒：因為非同步傳輸，主程式結束前稍微等一下，確保 Log 發送完畢
	time.Sleep(2 * time.Second)
	slog.Info("測試結束，關閉程式")
}
