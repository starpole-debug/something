export const usePlaceholders = (context) => {
  const store = context?.store || (process.client ? window.$nuxt?.$store : null)
  if (!store) {
    return {}
  }
  return store.state.config.placeholders
}
