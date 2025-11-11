# 基础设施

提供开发环境编排与数据库初始化。

## 目录
- `docker-compose.yml`：本地多服务编排（前端、后端、PostgreSQL+pgvector、Redis）
- `env/.env.example`：API 服务所需的默认环境变量模板
- `db/migrations`：数据库初始化脚本，自动在容器启动时执行

## 使用
```bash
cd infrastructure
cp env/.env.example env/.env   # 若需自定义变量
docker compose up --build
```

启动后：
- Nuxt 前端：http://localhost:3000
- Go API：http://localhost:8080/api
- PostgreSQL：localhost:5432（用户/密码 postgres）
- Redis：localhost:6379

## 数据与扩展
- `postgres-data`、`redis-data` 挂载为命名卷，确保重启后数据仍在。
- 若要接入真实嵌入服务，可在后端 `.env` 中调整 `EMBEDDING_MODEL` 并扩展 `jobs/` Worker。
