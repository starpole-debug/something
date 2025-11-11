export default {
  target: 'server',
  ssr: true,
  head: {
    titleTemplate: `%s · {{APP_NAME}}`,
    title: '{{APP_NAME}}',
    htmlAttrs: { lang: 'zh-CN' },
    meta: [
      { charset: 'utf-8' },
      { name: 'viewport', content: 'width=device-width, initial-scale=1' },
      { hid: 'description', name: 'description', content: 'AI 角色对话社区平台' }
    ],
    link: [
      { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' }
    ]
  },
  css: ['@/assets/styles/main.scss'],
  plugins: [
    '~/plugins/axios.js',
    '~/plugins/placeholders.client.js'
  ],
  components: true,
  buildModules: [
    '@nuxtjs/eslint-module'
  ],
  modules: [
    '@nuxtjs/axios',
    '@nuxtjs/pwa'
  ],
  axios: {
    baseURL: process.env.API_BASE_URL || 'http://localhost:8080/api'
  },
  env: {
    BRAND_COLOR: process.env.BRAND_COLOR || '#6E56CF'
  },
  loading: { color: process.env.BRAND_COLOR || '#6E56CF' },
  router: {
    middleware: ['config-loader']
  },
  build: {
    extractCSS: true
  }
}
