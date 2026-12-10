---
outline: deep
---

# Docker Compose 快速部署

用三个容器跑起完整系统：MySQL、Redis、以及前后端一体的应用镜像。适合快速验证、
内网部署和小规模上线，无需在服务器上安装 Node、Go 或编译环境。

## 前置条件

- 已安装 Docker 20.10+ 与 Docker Compose v2（`docker compose version` 可正常输出）
- 服务器可访问镜像仓库 `crpi-svwhn8x8nvask31h.cn-beijing.personal.cr.aliyuncs.com`
- 应用端口未被占用（默认 `8199`）

```shell
docker --version
docker compose version
```

## 一键启动

```shell
cd deploy
./run.sh
```

脚本会自动完成：

1. 生成 `.env`，其中数据库密码、Redis 密码、JWT 密钥均为随机值（文件权限 600）
2. 拉取三个镜像并启动容器
3. 等待应用健康检查通过后输出访问地址

启动成功后访问 `http://<服务器IP>:8199/`，初始账号 **admin / 123456**，
登录后请立即修改密码。

> 首次启动 MySQL 需要初始化 28 张表并导入基础数据，通常耗时 30~60 秒。
> 脚本最多等待 180 秒，超时会打印容器状态。

## 手动启动

不使用脚本时：

```shell
cd deploy
cp .env.example .env     # 修改其中的密码与 JWT 密钥
docker compose up -d
docker compose ps
```

`.env` 中的 `JWT_SIGNING_KEY` 必须填写足够长的随机字符串，留空会导致登录失败。
可用 `openssl rand -hex 32` 生成。

## 环境变量

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `REGISTRY` | 阿里云个人版仓库前缀 | 镜像仓库地址 |
| `APP_TAG` | `latest` | 应用镜像标签，可选 `v0.0.1` |
| `APP_PORT` | `8199` | 应用对外端口 |
| `MYSQL_ROOT_PASSWORD` | 随机生成 | MySQL root 密码 |
| `MYSQL_DATABASE` | `xiu_admin` | 数据库名 |
| `MYSQL_USER` | `xiu_admin` | 应用数据库账号 |
| `MYSQL_PASSWORD` | 随机生成 | 应用数据库密码 |
| `REDIS_PASSWORD` | 随机生成 | Redis 密码 |
| `JWT_SIGNING_KEY` | 随机生成 | JWT 签名密钥 |

应用侧无需手工维护配置文件：镜像入口脚本会从模板生成 `config.yaml`，并用
`XGEN_DB_LINK`、`XGEN_REDIS_ADDRESS`、`XGEN_REDIS_PASS`、`XGEN_JWT_KEY`
注入实际值。

## 常用命令

```shell
./run.sh            # 启动（等价于 up）
./run.sh status     # 查看容器状态与健康检查
./run.sh logs       # 跟踪应用日志
./run.sh restart    # 重建应用容器（修改 .env 后执行）
./run.sh down       # 停止容器，保留数据卷
./run.sh destroy    # 停止并删除数据卷（数据清空，需输入 yes 确认）
```

也可以直接使用 compose 命令：

```shell
docker compose up -d
docker compose logs -f app
docker compose down
```

## 服务构成

| 服务 | 镜像 | 说明 |
| --- | --- | --- |
| `mysql` | `xjzlpublic/mysql:8.0` | 首次启动自动导入 `deploy/mysql/init/` 下的 SQL |
| `redis` | `xjzlpublic/redis:7.2` | 缓存与队列，开启 AOF 持久化 |
| `app` | `xjzlpublic/xiu-admin` | 前后端一体，仅此服务对外暴露端口 |

MySQL 与 Redis 只在 compose 内部网络可达，不映射宿主机端口，避免与服务器上
已有的数据库冲突。

## 数据持久化

| 数据卷 | 容器路径 | 内容 |
| --- | --- | --- |
| `xiuadmin_mysql-data` | `/var/lib/mysql` | 数据库数据 |
| `xiuadmin_redis-data` | `/data` | Redis AOF |
| `xiuadmin_app-upload` | `/app/resource/upload` | 上传文件 |
| `xiuadmin_app-log` | `/app/resource/log` | 运行日志 |
| `xiuadmin_app-cache` | `/app/resource/cache` | 文件缓存 |

备份数据库：

```shell
docker exec xiuadmin-mysql sh -c \
  'exec mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction xiu_admin' \
  > backup-$(date +%F).sql
```

## 初始化数据说明

`deploy/mysql/init/01-xiu_admin.sql` 是完整基线，包含建表与初始数据（管理员、
租户、部门、菜单、角色、字典等）。该基线已包含 `docs/db/` 下历史迁移的字段，
因此不再叠加执行增量脚本，否则会因字段重复导致初始化中断。

初始化脚本仅在 MySQL 数据目录为空时执行一次，重启容器不会重复导入。

## 反向代理

生产环境建议前置 Nginx 并启用 HTTPS。应用为 hash 路由（地址形如
`/#/system/user`），无需配置 SPA history 回退：

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://127.0.0.1:8199;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        # 覆盖而不是追加：避免客户端自带 X-Forwarded-For 被应用误信
        proxy_set_header X-Forwarded-For $remote_addr;
        proxy_set_header X-Forwarded-Proto $scheme;
    }

    # 服务器监控页面的 WebSocket
    location /api/v1/monitor/ws {
        proxy_pass http://127.0.0.1:8199;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "Upgrade";
        proxy_read_timeout 600s;
    }
}
```

> 如果使用反向代理，需要在 `server.trustedProxies` 中填入反代地址（IP 或 CIDR，例如
> `["127.0.0.1/32"]`），应用才会采用 `X-Real-IP`；未配置时一律以 TCP 连接来源为准，
> 客户端伪造 `X-Forwarded-For` 不会生效。

## 更新版本

```shell
cd deploy
./run.sh down
# 修改 .env 中的 APP_TAG，或保持 latest
./run.sh
```

数据卷会保留，更新镜像不会影响已有数据。

## 常见问题

**登录返回 500 Internal Panic**

多为 `database.memorydb` 配置缺失。角色、菜单、字典等表依赖内存库，镜像内的
`config_default.yaml` 已内置该段配置。若使用自定义配置，请确认包含：

```yaml
database:
  memorydb:
    link: "sqlite::@file(:memory:)"
```

**页面一直停在加载动画**

镜像版本过旧。早期构建存在前端产物引用绝对路径的问题，会报
`importModule is not defined`。请拉取 `v0.0.1` 及之后的镜像。

**登录提示验证码错误**

验证码存放在应用进程内存中，有效期 120 秒且一次性使用。容器重启后旧的
验证码会全部失效，刷新页面重新获取即可。

**首次启动 MySQL 报 SQL 错误**

确认 `deploy/mysql/init/` 下只有基线脚本。若数据卷非空，初始化脚本不会再次
执行；需要重新初始化时用 `./run.sh destroy` 清空数据卷。

**端口被占用**

修改 `.env` 中的 `APP_PORT` 后执行 `./run.sh`。MySQL 与 Redis 不映射宿主机
端口，无需关心 3306、6379 是否被占用。

## 自行构建镜像

需要修改代码后重新打包时，在仓库根目录执行：

```shell
./build/build.sh v0.0.1
```

构建产物为 `xiuadmin:v0.0.1`，推送前需重新打上仓库标签：

```shell
REG=crpi-svwhn8x8nvask31h.cn-beijing.personal.cr.aliyuncs.com/xjzlpublic
docker tag xiuadmin:v0.0.1 $REG/xiu-admin:v0.0.1
docker push $REG/xiu-admin:v0.0.1
```

构建细节见 `build/README.md`。
