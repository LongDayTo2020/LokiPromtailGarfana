# ==========================================
# 第一階段：編譯環境 (Builder)
# ==========================================
# 使用官方 Go 映像檔作為基底
FROM golang:1.25-alpine AS builder

# 設定工作目錄
WORKDIR /app

# 先複製 go.mod 和 go.sum (如果有用到第三方套件如 slog-loki)
# 這一步可以利用 Docker Cache，加速後續打包
COPY go.mod go.sum* ./
RUN go mod download

# 複製所有程式碼
COPY . .

# 編譯 Go 程式 (關閉 CGO 讓二進制檔可以跨平台獨立執行)
RUN CGO_ENABLED=0 GOOS=linux go build -o myapp .

# ==========================================
# 第二階段：極簡運行環境 (Runner)
# ==========================================
# 使用 alpine 這種極小的基底映像檔
FROM alpine:latest

# 安裝時區資料與憑證 (如果是打外部 API 或 Loki HTTPS 會需要)
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# 把第一階段編譯好的執行檔複製過來
COPY --from=builder /app/myapp .

# 執行程式
CMD ["./myapp"]