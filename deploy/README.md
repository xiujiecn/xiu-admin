# XiuAdmin 一键部署

三个容器组成完整运行环境，全部镜像来自阿里云个人版仓库：

| 服务 | 镜像 | 说明 |
| --- | --- | --- |
| `mysql` | `xjzlpublic/mysql:8.0` | 数据库，首次启动自动导入初始化 SQL |
| `redis` | `xjzlpublic/redis:7.2` | 缓存与队列，开启 AOF 持久化 |
| `app` | `xjzlpublic/xiu-admin:v0.0.1` | 前后端一体，对外只暴露一个端口 |

MySQL 与 Redis 只在内部网络可达，不映射到宿主机端口。

## 快速开始

```bash
cd deploy
./run.sh
```

首次执行会自动：

1. 生成 `.env`（随机数据库密码、Redis 密码、JWT 密钥，权限 600）
2. 拉取镜像并启动三个容器
3. 等待应用健康检查通过后输出访问地址

启动完成后访问 `http://<服务器IP>:8199/`，初始账号 **admin / 123456**，
登录后请立即修改密码。

## 常用命令

```bash
./run.sh            # 启动（等价于 up）
./run.sh status     # 查看容器状态与健康检查
./run.sh logs       # 跟踪应用日志
./run.sh restart    # 重建应用容器（改 .env 后用）
./run.sh down       # 停止容器，保留数据卷
./run.sh destroy    # 停止并删除数据卷（数据清空，需输入 yes 确认）
```

也可以直接使用 docker compose：

```bash
docker compose up -d
docker compose ps
docker compose logs -f app
```

## 环境变量

`run.sh` 会自动生成 `.env`；手工部署时可复制 `.env.example` 修改：

| 变量 | 默认值 | 说明 |
| --- | --- | --- |
| `REGISTRY` | 阿里云个人版仓库前缀 | 镜像仓库地址 |
| `APP_TAG` | `latest` | 应用镜像标签，可选 `v0.0.1` |
| `APP_PORT` | `8199` | 应用对外端口 |
| `MYSQL_ROOT_PASSWORD` | 随机生成 | MySQL root 密码 |
| `MYSQL_DATABASE` | `xiu_admin` | 数据库名 |
| `MYSQL_USER` / `MYSQL_PASSWORD` | `xiu_admin` / 随机生成 | 应用使用的数据库账号 |
| `REDIS_PASSWORD` | 随机生成 | Redis 密码 |
| `JWT_SIGNING_KEY` | 随机生成 | JWT 签名密钥，为空会导致登录失败 |

> 应用侧通过 `XGEN_DB_LINK`、`XGEN_REDIS_ADDRESS`、`XGEN_REDIS_PASS`、
> `XGEN_JWT_KEY` 注入配置，由镜像入口脚本写入 `config.yaml`，无需手工维护配置文件。

## 初始化数据

`mysql/init/01-xiu_admin.sql` 是完整基线：28 张业务表 + 初始数据
（管理员、租户、部门、菜单、角色、字典等）。

- 仅在 MySQL 数据目录为空时执行，重启不会重复导入
- 增量变更记录见仓库 `docs/db/`；该基线已包含 2026-07-08 两次迁移的字段，
  因此不再重复执行增量脚本，否则会因字段重复导致初始化中断
- 支付相关表（`t_pay_*`、`t_mch_*` 等）属于历史遗留，代码未引用，未包含在基线中

## 数据持久化

| 卷 | 挂载点 | 内容 |
| --- | --- | --- |
| `xiuadmin_mysql-data` | `/var/lib/mysql` | 数据库数据 |
| `xiuadmin_redis-data` | `/data` | Redis AOF |
| `xiuadmin_app-upload` | `/app/resource/upload` | 上传文件 |
| `xiuadmin_app-log` | `/app/resource/log` | 运行日志 |
| `xiuadmin_app-cache` | `/app/resource/cache` | 文件缓存 |

备份数据库：

```bash
docker exec xiuadmin-mysql sh -c \
  'exec mysqldump -uroot -p"$MYSQL_ROOT_PASSWORD" --single-transaction xiu_admin' \
  > backup-$(date +%F).sql
```

## 排查

```bash
# 健康检查
docker inspect --format '{{.Name}} {{.State.Health.Status}}' xiuadmin-mysql xiuadmin-redis xiuadmin-app

# 应用是否连上数据库/Redis
docker compose logs app | grep -iE 'error|panic|memorydb'

# 手动验证接口
curl http://127.0.0.1:8199/api/v1/info
```

常见问题：

1. **登录返回 500 Internal Panic**：多为 `database.memorydb` 配置缺失。
   角色、菜单、字典等表依赖内存库，镜像内的 `config_default.yaml` 已内置该段。
2. **登录提示 JWT 相关错误**：`JWT_SIGNING_KEY` 为空。`config.yaml` 在容器可写层，
   不在数据卷里，修改 `.env` 后 `./run.sh restart` 会重建容器并重新渲染配置。
3. **首次启动 MySQL 报 SQL 错误**：确认 `mysql/init/` 下只保留基线脚本，
   数据卷非空时不会重新导入。

## 端口冲突

宿主机 3306/6379 已被占用也不影响，compose 不映射这两个端口。
若 8199 被占用，修改 `.env` 中 `APP_PORT` 后重新 `./run.sh`。
