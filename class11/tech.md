# Week 11：部署与 Docker 化

> 类比背景：部署一个 Node.js 服务非常繁琐——要在服务器装 Node，上传所有 `.js` 代码，再运行 `npm install` 拉取巨量依赖，最后用 `pm2` 或 `forever` 守护进程运行。
> **而在 Go 中，你只需一步：编译成一个孤零零的、没有任何依赖的二进制文件，直接扔到服务器上运行即可！**

---

## 1. 编译 (go build)

> Go 是静态编译语言。`go build` 会把你的代码和所有的第三方库打包成一个单一的可执行文件。

```bash
# 在含有 main.go 的目录下执行
go build -o myapp

# 运行产物
./myapp
```
> 这个 `myapp` 文件哪怕扔到一台什么都没装（没装 Go，也没装任何库）的机器上，也能直接跑起来。这就是 Go 语言部署最核心的优势。

---

## 2. 交叉编译 (Cross Compilation)

> 你在 Mac (macOS + ARM) 上写代码，服务器是 Linux (Linux + AMD64)。在 Go 中，你不需要在服务器上编译，可以在 Mac 上直接跨平台编译出 Linux 的可执行文件。

只需设置两个环境变量 `GOOS` (目标操作系统) 和 `GOARCH` (目标 CPU 架构)：

```bash
# 编译出适用于 Linux AMD64 架构的二进制文件
GOOS=linux GOARCH=amd64 go build -o myapp-linux main.go

# 编译出适用于 Windows 的 exe
GOOS=windows GOARCH=amd64 go build -o myapp.exe main.go
```

---

## 3. Docker 多阶段构建 (Multi-stage Build)

> 即使有了单独的二进制文件，在现代云原生架构中，我们依然推荐用 Docker 将项目打包成镜像。
> 为了让镜像体积做到最小（一般只有十几MB），我们会使用 Docker 的**多阶段构建**：在一个容器里编译，把编译好的产物拷贝到一个极小（甚至空）的新容器中。

### 标准的 Go Dockerfile
在你的项目根目录下创建 `Dockerfile`：

```dockerfile
# ==========================================
# 阶段 1：构建阶段（使用完整的 Go 官方镜像）
# ==========================================
FROM golang:1.21-alpine AS builder

# 启用 Go Modules 并设置代理（如果在国内）
ENV GO111MODULE=on \
    GOPROXY=https://goproxy.cn,direct

# 设置工作目录
WORKDIR /app

# 优先拷贝 mod 文件并下载依赖（利用缓存）
COPY go.mod go.sum ./
RUN go mod download

# 拷贝全部源代码
COPY . .

# 编译成名为 'main' 的二进制文件，禁用 CGO 会让文件更纯净独立
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o main .

# ==========================================
# 阶段 2：运行阶段（使用极致轻量的 alpine 镜像）
# ==========================================
FROM alpine:latest

# 设置工作目录
WORKDIR /app

# 从 builder 阶段把编译好的 'main' 文件复制过来
COPY --from=builder /app/main .

# 如果你的项目有配置文件，也需要拷贝过来
# COPY --from=builder /app/config.yaml .

# 暴露端口
EXPOSE 8080

# 启动程序
CMD ["./main"]
```

### 构建与运行
```bash
# 构建镜像
docker build -t my-go-app:v1 .

# 运行镜像
docker run -p 8080:8080 -d my-go-app:v1
```

---

## 💡 课后实践大题：跑通你的第一个 Go Docker 镜像

> 🎯 **目的**：体验极小体积的 Go 镜像。

**题目要求：**

1. 随便新建一个文件夹，初始化 `go mod init deploy-test`。
2. 创建一个极其简单的 `main.go`，使用原生的 `http.HandleFunc` 写一个监听 `8080` 端口返回 `"Hello from Docker!"` 的 Web 服务。
3. 把上方教程里的 `Dockerfile` 抄下来放进去。
4. 运行 `docker build -t hello-go .` 构建它。
5. 运行 `docker images` 查看 `hello-go` 镜像的体积（你会惊呆的，相比于 Node 动辄几百MB的镜像，Go 可能不到 20MB）。
6. 用 `docker run` 把它跑起来，用浏览器访问 `http://localhost:8080` 测试成功。

*(本题偏重实操，无需书写逻辑复杂的代码，不提供参考代码，勇敢尝试命令行吧！)*