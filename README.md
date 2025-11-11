# {{APP_NAME}} Platform

“像 SillyTavern、但更傻瓜、更社交、更好上手” 的 AI 角色对话平台脚手架。前端采用 Nuxt 2，后端使用 Go + PostgreSQL + pgvector + Redis，支持占位符与模块化配置，可交由自动化 Prompt 填充内容。

## 功能模块
- 发现页：频道切换、用途/语气/能力筛选、榜单与骨架屏
- 搜索：统一入口、分类结果、探索扩展
- 角色详情：设定预览、示例对话、收藏/克隆、评价区、版本日志
- 快速开聊 & 聊天页：向导、资料抽屉（RAG）、记忆胶囊、下一步建议
- 创作者中心：所见即所得编辑器、模板克隆、版本管理
- 社区：互动动态、克隆树、主题合辑、挑战赛占位
- 商店：会员权益、代币、装饰、打赏
- 通知中心：系统/创作者/评论/活动/任务分类
- 管理台：KPI 看板、推荐位配置、审核队列

## 目录结构
- `frontend/` Nuxt 2 客户端，内置占位符与骨架组件
- `backend/` Go API 服务，提供 REST/JSON 接口、Redis 会话缓存、pgvector 示例
- `infrastructure/` Docker Compose、环境变量模板、数据库迁移
- `docs/` 架构文档

## 快速开始
```bash
cd infrastructure
cp env/.env.example env/.env
docker compose up --build
```
前端：http://localhost:3000  ｜  API：http://localhost:8080/api

## 占位符
所有文案（品牌、频道、开聊预设、徽章、会员、空态、登录、回退提示）均以 `{{PLACEHOLDER}}` 形式呈现，可由后端 `/api/config/ui` 或外部工具更新。

## 下一步建议
1. 将种子数据替换为真实查询与模型对接
2. 接入鉴权（OAuth/邮箱）与权限控制
3. 扩展聊天流式输出（SSE/WebSocket）与实际嵌入服务
4. 编写自动化测试（前端组件测试 / 后端集成测试）
