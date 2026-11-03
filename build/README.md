# XiuAdmin 单容器部署

前后端打进同一个镜像：前端静态产物落到后端 `resource/public/` 目录，由 GoFrame
同时提供页面与 API，只需暴露一个端口。

## 镜像构成

| 阶段 | 基础镜像 | 作用 |
| --- | --- | --- |
| `frontend-builder` | `xjzlpublic/node:26-alpine3.24` | pnpm 安装依赖并构建 `@vben/web-antd` |
| `backend-builder` | `xjzlpublic/golangalpine:1.27-alpine3.24` | 静态编译 Go 服务（`CGO_ENABLED=0`，linux/amd64） |
| `runtime` | `xjzlpublic/alpine:3.24` | 运行二进制，非 root 用户（uid 1000） |

镜像仓库前缀默认为 `crpi-svwhn8x8nvask31h.cn-beijing.personal.cr.aliyuncs.com/xjzlpublic`，
可通过 `--build-arg REGISTRY=...` 覆盖。

## 构建

在**仓库根目录**执行（构建上下文需同时包含 `server/` 和 `vue/`）：

```bash
# 直接构建
docker build --platform linux/amd64 -f build/Dockerfile -t xiuadmin:latest .

# 或用脚本（自动注入 commit / 构建时间到版本信息）
./build/build.sh v0.0.1
```

## 运行

镜像内**不含** `config.yaml`。首次启动时入口脚本会从 `config_default.yaml` 生成，
并用环境变量覆盖关键项：

| 环境变量 | 对应配置项 | 说明 |
| --- | --- | --- |
| `XGEN_DB_LINK` | `database.default.link` | 完整 MySQL 连接串 |
| `XGEN_REDIS_ADDRESS` | `redis.default.address` | Redis 地址 |
| `XGEN_REDIS_PASS` | `redis.default.pass` | Redis 密码 |
| `XGEN_JWT_KEY` | `jwt.signingKey` | **必填**，为空则登录失败 |
| `XGEN_SERVER_ADDRESS` | `server.address` | 监听地址，默认 `:8199` |
| `XGEN_API_PREFIX` | 前端 `VITE_GLOB_API_URL` | 默认 `/api/v1` |

```bash
docker run -d --name xiuadmin \
  -p 8199:8199 \
  -e XGEN_DB_LINK="mysql:root:your_password@tcp(10.0.0.5:3306)/xiu_admin?charset=utf8mb4&parseTime=True&loc=Asia%2FShanghai" \
  -e XGEN_REDIS_ADDRESS="10.0.0.5:6379" \
  -e XGEN_REDIS_PASS="your_redis_password" \
  -e XGEN_JWT_KEY="$(openssl rand -hex 32)" \
  -v /data/xiuadmin/upload:/app/resource/upload \
  -v /data/xiuadmin/log:/app/resource/log \
  xiuadmin:latest
```

访问 `http://<host>:8199/`。

若已有完整配置文件，也可直接挂载，入口脚本检测到后不再生成：

```bash
-v /etc/xiuadmin/config.yaml:/app/config/config.yaml:ro
```

## 接口前缀说明

前端生产构建里 `VITE_GLOB_API_URL=/api`，而后端接口挂在 `/api/v1`。开发环境由
Vite 代理做 `/api → /api/v1` 重写，容器内没有该代理，因此入口脚本会改写运行时
外置配置 `resource/public/_app.config.js`，把前缀指向 `/api/v1`。

该文件由 `vite-extra-app-config` 插件生成，是运行时可修改的 `window` 全局变量，
无需重新构建镜像即可调整。

## 健康检查

镜像内置 `HEALTHCHECK`，请求 `/api/v1/info`：

```bash
docker inspect --format '{{.State.Health.Status}}' xiuadmin
```

## 注意事项

1. **配置文件不入镜像**：`.dockerignore` 已排除 `server/config/config.yaml` 与
   `server/hack/config.yaml`，避免真实凭据被打进镜像层。
2. **前端为 hash 路由**（`VITE_ROUTER_HISTORY=hash`），页面地址形如
   `/#/system/user`，无需配置 SPA history 回退。
3. **上传与日志需挂载卷**，否则容器重建后数据丢失。
4. 数据库与 Redis 需提前就绪；容器不会自动建库建表，首次部署请先导入
   `docs/db/` 下的 SQL。
5. 镜像按 linux/amd64 构建；在 Apple Silicon 上运行会走模拟，仅用于本地验证。
