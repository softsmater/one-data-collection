# Docker运行指南

以下是通过Docker启动应用程序并使用8090端口的步骤：

## 1. 构建Docker镜像

在项目根目录执行以下命令构建Docker镜像：

```bash
docker build -t music-api-service .
```

## 2. 运行Docker容器

使用以下命令运行Docker容器，并将容器的8090端口映射到主机的8090端口：

```bash
docker run -d -p 8090:8090 --name music-api-container music-api-service
```

## 3. 访问应用程序

容器启动后，您可以通过以下URL访问应用程序：

http://localhost:8090/web/index.html

## 4. 查看容器日志

如果需要查看应用程序日志，可以使用以下命令：

```bash
docker logs music-api-container
```

## 5. 停止容器

当您需要停止容器时，可以使用以下命令：

```bash
docker stop music-api-container
```

## 6. 启动已停止的容器

如果您需要重新启动已停止的容器，可以使用以下命令：

```bash
docker start music-api-container
```