# LokiPromtailGrafana (LPG Stack POC)

這是一個展示如何整合 Grafana Loki、Promtail 與 Grafana (LPG Stack) 的概念驗證 (POC) 專案。本專案透過 Go 語言的 `slog` 套件，直接將日誌 (Logs) 推送到 Loki，並透過 Promtail 收集容器日誌。

## 專案組件

本專案使用 Docker Compose 啟動以下服務：

1.  **Grafana**: 視覺化介面，用於查詢與展示日誌（預設埠：`3000`）。
2.  **Loki**: 日誌儲存與搜尋引擎（預設埠：`3100`）。
3.  **Promtail**: 日誌收集器，負責抓取 Docker 容器日誌並發送到 Loki。
4.  **Go Application**: 示範程式，使用 `slog-loki` 直接推送結構化日誌。

## 環境需求

- Docker & Docker Compose
- Go 1.25+ (若要執行 Go 程式)

## 事前準備

在使用 Docker 收集日誌之前，請先安裝 Loki Docker Driver 插件：

```bash
docker plugin install grafana/loki-docker-driver:latest --alias loki --grant-all-permissions
```

## 快速開始

### 1. 建構與啟動服務

首先，建構 Go 應用程式鏡像：

```bash
docker buildx build -t loki-promtail-garfana:test.1 .
```

接著，使用 Docker Compose 啟動所有必要的服務：

```bash
docker-compose up -d
```

啟動後，你可以透過以下網址存取服務：
- Grafana: [http://localhost:3000](http://localhost:3000)
- Loki API: [http://localhost:3100/ready](http://localhost:3100/ready)

### 2. 執行 Go 測試程式

執行 `main.go` 來產生測試日誌並推送到 Loki：

```bash
go run main.go
```

該程式會模擬輸出不同等級的日誌（Info, Warn, Error）。

## Grafana 設定

1.  登入 Grafana ([http://localhost:3000](http://localhost:3000))。
    - 預設已開啟匿名管理員模式，不需輸入帳號密碼。
2.  前往 **Connections** -> **Data sources**。
3.  新增 **Loki** 資料源。
4.  在 URL 欄位輸入 `http://loki:3100`。
5.  點擊 **Save & test**。
6.  前往 **Explore** 頁面即可查詢日誌：
    - 查詢 `main.go` 產生的日誌：`{app="slog.loki.example"}`
    - 查詢 Promtail 收集的容器日誌：`{job="docker_containers"}` (取決於 `promtail-config.yaml` 設定)

## 檔案說明

- `docker-compose.yml`: 定義 LPG stack 服務。
- `main.go`: Go 語言範例，展示如何使用 `slog` 與 Loki 整合。
- `promtail-config.yaml`: Promtail 的設定檔，定義日誌抓取規則。
- `go.mod` / `go.sum`: Go 套件依賴管理。
