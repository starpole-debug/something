export default ({ app }, inject) => {
  if (!process.client) {
    inject('placeholders', {})
    return
  }

  const defaults = {
    APP_NAME: 'Project {{APP_NAME}}',
    BRAND_COLOR: '#6E56CF',
    HOMEPAGE_BANNER_TITLE: '{{HOMEPAGE_BANNER_TITLE}}',
    HOMEPAGE_BANNER_SUBTITLE: '{{HOMEPAGE_BANNER_SUBTITLE}}',
    HOMEPAGE_CTA: '{{HOMEPAGE_CTA}}',
    CHANNEL_RECOMMENDED: '{{CHANNEL_RECOMMENDED}}',
    CHANNEL_TRENDING: '{{CHANNEL_TRENDING}}',
    CHANNEL_EDITOR_PICK: '{{CHANNEL_EDITOR_PICK}}',
    CHANNEL_FOLLOWING: '{{CHANNEL_FOLLOWING}}',
    CHANNEL_ALL: '{{CHANNEL_ALL}}',
    CHANNEL_EVENTS: '{{CHANNEL_EVENTS}}',
    PREFILL_1: '{{PREFILL_1}}',
    PREFILL_2: '{{PREFILL_2}}',
    PREFILL_3: '{{PREFILL_3}}',
    BADGE_RAG: '{{BADGE_RAG}}',
    BADGE_WEB: '{{BADGE_WEB}}',
    BADGE_VISION: '{{BADGE_VISION}}',
    BADGE_MULTIAGENT: '{{BADGE_MULTIAGENT}}',
    PLAN_NAME_FREE: '{{PLAN_NAME_FREE}}',
    PLAN_NAME_STANDARD: '{{PLAN_NAME_STANDARD}}',
    PLAN_NAME_PREMIUM: '{{PLAN_NAME_PREMIUM}}',
    TOKEN_PACK_LABELS: '{{TOKEN_PACK_LABELS}}',
    EMPTY_DISCOVER_HINT: '{{EMPTY_DISCOVER_HINT}}',
    EMPTY_CHAT_EXAMPLES: '{{EMPTY_CHAT_EXAMPLES}}',
    LOGIN_WITH_EMAIL: '{{LOGIN_WITH_EMAIL}}',
    LOGIN_WITH_GOOGLE: '{{LOGIN_WITH_GOOGLE}}',
    FALLBACK_COPY: '{{FALLBACK_COPY}}'
  }

  const windowConfig = window.__appPlaceholders || {}
  const placeholders = { ...defaults, ...windowConfig }
  window.__appPlaceholders = placeholders
  inject('placeholders', placeholders)
}
