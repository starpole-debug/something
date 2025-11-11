export default function ({ $axios, redirect }) {
  $axios.onRequest((config) => {
    // Allow backend to drive placeholder colors via header override
    if (process.client) {
      const brand = window?.__appPlaceholders?.BRAND_COLOR
      if (brand) {
        config.headers['x-brand-color'] = brand
      }
    }
    return config
  })

  $axios.onError((error) => {
    if (error.response && error.response.status === 401) {
      redirect('/auth/login')
    }
    return Promise.reject(error)
  })
}
