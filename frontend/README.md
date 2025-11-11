# {{APP_NAME}} Frontend

Nuxt 2 实现的多模块前端，覆盖发现、聊天、创作者中心、社区、商店、通知与管理台。

## 本地开发
```bash
npm install
npm run dev
```

## 目录结构
- `pages/` 页面级路由，对应产品 IA
- `components/` 复用组件，包括频道切换、角色卡、聊天消息等
- `store/` Vuex 模块，负责配置占位符与开关
- `plugins/` Axios 拦截器、占位符注入
- `middleware/` 远程配置加载
- `composables/` 轻量工具函数

## 占位符一览
页面文案依赖后端 `/api/config/ui` 返回的 placeholders，默认值为：
- 品牌/主文案：`{{APP_NAME}}`、`{{BRAND_COLOR}}`、`{{HOMEPAGE_BANNER_TITLE}}` 等
- 频道：`{{CHANNEL_RECOMMENDED}}`、`{{CHANNEL_TRENDING}}` …
- 开聊预设：`{{PREFILL_1}}`、`{{PREFILL_2}}`、`{{PREFILL_3}}`
- 徽章：`{{BADGE_RAG}}`、`{{BADGE_WEB}}`、`{{BADGE_VISION}}`、`{{BADGE_MULTIAGENT}}`
- 会员：`{{PLAN_NAME_FREE}}`、`{{PLAN_NAME_STANDARD}}`、`{{PLAN_NAME_PREMIUM}}`、`{{TOKEN_PACK_LABELS}}`
- 空态/提示：`{{EMPTY_DISCOVER_HINT}}`、`{{EMPTY_CHAT_EXAMPLES}}`
- 登录：`{{LOGIN_WITH_EMAIL}}`、`{{LOGIN_WITH_GOOGLE}}`
- 回退提示：`{{FALLBACK_COPY}}`

## 状态示意
- 发现页：频道 + 筛选 + 榜单骨架
- 角色详情：设定、示例、变更日志、评价
- 聊天页：消息流、建议气泡、资料抽屉、记忆胶囊
- 创作者中心：所见即所得编辑器、模板克隆
- 社区：互动流、克隆树、挑战赛
- 商店：会员权益卡片、装饰打赏
- 通知：多分类筛选
- 管理台：KPI 看板、推荐位、审核队列
