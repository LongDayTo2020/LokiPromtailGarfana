package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"github.com/prometheus/common/model"
)

// 模擬 Loki Client 的 Handle 方法
type mockLokiClient struct{}

func (m *mockLokiClient) Handle(labels model.LabelSet, t time.Time, msg string) error {
	// 在這裡我們印出收到的標籤和訊息
	h := slog.NewJSONHandler(os.Stdout, nil)
	r := slog.NewRecord(t, slog.LevelInfo, msg, 0)
	for k, v := range labels {
		r.AddAttrs(slog.String(string(k), string(v)))
	}
	return h.Handle(context.Background(), r)
}

func (m *mockLokiClient) HandleWithMetadata(labels model.LabelSet, t time.Time, msg string, metadata any) error {
	// 如果開啟了 HandleRecordsWithMetadata，這裡會被呼叫
	// 我們可以觀察 metadata 的內容
	// 由於 metadata 類型在不同版本可能不同，這裡簡化處理
	return m.Handle(labels, t, msg)
}
