# 音乐信息API服务

一个使用Go语言编写的Web服务，用于接收歌曲名称并调用第三方API获取音乐详细信息。

## 功能特性

- 提供HTTP接口接收歌曲名称查询参数
- 调用第三方API获取音乐详细信息
- 返回JSON格式的音乐信息响应
- 包含模拟数据支持，便于测试和演示

## 技术栈

- Go 1.22+
- 标准库: `net/http`, `encoding/json`, `fmt`, `log`, `os`

## 安装和配置

### 前提条件

- 安装Go 1.22或更高版本
- 配置Go环境变量```
## 安装和配置

### 步骤

1. 确保已安装Go 1.22+
2. 克隆此仓库
3. 进入项目目录
4. 复制.env.example为.env并配置环境变量
5. 初始化依赖：
```bash
go mod tidy
```
## 运行方法

### 开发环境

```bash
go run cmd/server/main.go
```
### 构建并运行
```bash
go build -o music-api
source .env  # 加载环境变量（可选）
./music-api
```

## API使用说明

### 音乐信息查询接口

- **URL**: `/music/info`
- **Method**: `GET`
- **参数**:
  - `songName`: 歌曲名称（必填）
  - `artist`: 歌手名称（可选）

#### 示例请求
```bash
# 仅指定歌曲名称
curl "http://localhost:8080/music/info?songName=Hello"

# 同时指定歌曲名称和歌手
curl "http://localhost:8080/music/info?songName=Hello&artist=Adele"
```

#### 示例响应
```json
{
  "success": true,
  "data": {
    "song_name": "Hello",
    "artist": "Adele",
    "album": "25",
    "duration": 245,
    "release_date": "2015-10-23",
    "genres": [],
    "lyrics": "Hello, it's me...",
    "cover_url": "https://example.com/cover.jpg"
  }
}
```
## 项目结构

```
├── .dockerignore
├── .env.example
├── Dockerfile
├── README.md
├── api/
│   └── models.go         # API模型定义
├── cmd/
│   └── server/
│       └── main.go       # 应用入口点
├── config/
│   └── config.go         # 配置管理
├── go.mod                # 模块定义 (music-api-service)
├── internal/
│   ├── handlers.go       # HTTP处理器
│   ├── middleware.go     # 中间件
│   └── music_service.go  # 音乐服务实现
└── pkg/                  # 公共包(预留)
```

## 实际API集成说明

项目已集成真实的第三方音乐API `https://kw-api.cenguigui.cn`，无需额外配置API密钥。系统会自动将请求参数转换为API所需格式进行查询。

接口会根据提供的歌曲名称（和可选的歌手名称）查询音乐信息，并返回标准化的响应数据。当API不可用时，会返回模拟数据以确保服务可用性。

## 部署建议

### 本地开发环境
使用Go命令直接运行：
```bash
# 确保已安装Go 1.22+并配置好环境
go mod tidy
go run main.go
```

### Docker部署
1. 构建Docker镜像：
```bash
docker build -t music-api-service .
```

2. 运行Docker容器：
```bash
docker run -d -p 8080:8080 --env-file .env music-api-service
```

3. 如果你没有.env文件，可以直接在命令中传递环境变量：
```bash
docker run -d -p 8080:8080 -e PORT=8080 music-api-service
```

### 生产环境额外建议
1. 考虑使用Nginx作为反向代理，并配置SSL证书
2. 监控：建议添加Prometheus和Grafana监控服务运行状态
3. 使用Docker Compose管理多容器应用
4. 配置适当的资源限制和健康检查
5. 设置API调用超时和重试机制
6. 保护API密钥和敏感配置信息

## 许可证

MIT
