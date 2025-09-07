# 构建阶段
FROM golang:1.22-alpine AS builder

# 设置工作目录
WORKDIR /app

# 复制go.mod和go.sum文件
COPY go.mod .

# 下载依赖
RUN go mod tidy

# 复制源代码
COPY . .

# 编译应用程序
RUN CGO_ENABLED=0 GOOS=linux go build -o music-api ./cmd/server

# 运行阶段
FROM alpine:latest

# 设置工作目录
WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /app/music-api .

# 复制环境变量示例文件
COPY .env.example .

# 复制web目录
COPY web/ ./web/

# 设置默认端口环境变量
ENV HOST=0.0.0.0 PORT=8080 
# 暴露8080端口
EXPOSE $PORT

# 设置启动命令
CMD ["./music-api"]