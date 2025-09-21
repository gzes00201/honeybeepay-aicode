# 多階段建構 Dockerfile
# 第一階段：建構 Go 應用程式

FROM golang:1.21-alpine AS builder

# 設定工作目錄
WORKDIR /app

# 複製依賴檔案並下載依賴
COPY go.mod go.sum ./
RUN go mod download

# 複製原始碼並建構
COPY . .
RUN go build -o main .

# 第二階段：建立運行環境
FROM alpine:latest

# 安裝 CA 憑證
RUN apk --no-cache add ca-certificates

# 設定工作目錄
WORKDIR /root/

# 從建構階段複製執行檔
COPY --from=builder /app/main .

# 暴露端口
EXPOSE 8080

# 啟動應用程式
CMD ["./main"]