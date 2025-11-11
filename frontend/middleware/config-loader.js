export default async function ({ $axios, store, req }) {
  if (process.server) {
    // Avoid duplicate fetches for SSR requests; rely on Nuxt server runtime
    return
  }

  if (store.state.config.loaded) {
    return
  }

  try {
    const { data } = await $axios.get('/config/ui')
    window.__appPlaceholders = { ...window.__appPlaceholders, ...data.placeholders }
    store.commit('config/setConfig', data)
  } catch (error) {
    console.error('Failed to load remote config, using defaults', error)
    store.commit('config/markFallback')
  }
}
