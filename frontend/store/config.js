const defaultPlaceholders = {
  APP_NAME: '{{APP_NAME}}',
  BRAND_COLOR: '{{BRAND_COLOR}}',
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

export const state = () => ({
  loaded: false,
  placeholders: { ...defaultPlaceholders },
  toggles: {
    enablePayments: false,
    enableChallenges: true,
    enableMultiAgent: true,
    enableModeration: true,
    enableInvite: false
  }
})

export const mutations = {
  setConfig (state, payload) {
    state.loaded = true
    state.placeholders = { ...defaultPlaceholders, ...(payload.placeholders || {}) }
    state.toggles = { ...state.toggles, ...(payload.toggles || {}) }
  },
  markFallback (state) {
    state.loaded = true
    state.toggles = { ...state.toggles, fallback: true }
  }
}

export const getters = {
  placeholder: (state) => (key, fallback) => state.placeholders[key] || fallback
}
