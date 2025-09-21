# 多階段建構 Dockerfile
# 第一階段：建構 Angular 應用程式

FROM node:18-alpine AS builder

# 設定工作目錄
WORKDIR /app

# 複製 package.json 並安裝依賴
COPY honeybeepay-frontend/package*.json ./
RUN npm ci

# 複製原始碼並建構
COPY honeybeepay-frontend/ .
RUN npm run build

# 第二階段：建立 Nginx 運行環境
FROM nginx:alpine

# 複製建構好的 Angular 應用程式到 Nginx 目錄
COPY --from=builder /app/dist/honeybeepay-frontend /usr/share/nginx/html

# 複製 Nginx 配置檔案
COPY nginx.conf /etc/nginx/nginx.conf

# 暴露端口
EXPOSE 4200

# 啟動 Nginx
CMD ["nginx", "-g", "daemon off;"]