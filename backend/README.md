# {{APP_NAME}} Backend

Go 1.22 API 服务，为 Nuxt 前端提供角色、聊天、创作者、社区、商店、通知与管理台的数据接口。默认实现包含内存/Redis 缓存与 PostgreSQL + pgvector 集成占位。

## 启动
```bash
cd backend
 go run ./cmd/server
```

环境变量（可在根目录的 `.env` 或部署环境中配置）：
- `APP_NAME`
- `API_HOST` / `API_PORT`
- `POSTGRES_URL`
- `REDIS_URL`
- `FRONTEND_URL`
- `ENABLE_PAYMENTS` 等功能开关

## 主要模块
- `internal/api`：Chi 路由 + Handler
- `internal/services`：领域服务（角色、聊天、搜索、创作者、社区、商店、通知、管理台、向量）
- `internal/db`：PostgreSQL / Redis 客户端
- `internal/jobs`：异步 Worker（示例为向量入库）
- `internal/config`：环境配置解析

## pgvector 使用
`VectorService` 演示了如何将浮点数组写入 `vector` 列，可配合 `knowledge_base` 表与 RAG 流程。

## Redis 使用
`ChatService` 将会话缓存到 Redis，模拟“记忆胶囊”和“下一步建议”能力。

## TODO
- 替换占位种子数据为真实查询
- 补充鉴权中间件、速率限制与审计日志
- 与实际模型/向量服务（OpenAI、Azure、私有推理）联调

