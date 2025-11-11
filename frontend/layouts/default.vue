<template>
  <div class="layout">
    <aside class="sidebar">
      <h1>{{ placeholders.APP_NAME }}</h1>
      <nav>
        <nuxt-link to="/">发现</nuxt-link>
        <nuxt-link to="/search">搜索</nuxt-link>
        <nuxt-link to="/chat">聊天</nuxt-link>
        <nuxt-link to="/creator">创作者中心</nuxt-link>
        <nuxt-link to="/community">社区</nuxt-link>
        <nuxt-link to="/store">商店</nuxt-link>
        <nuxt-link to="/notifications">通知</nuxt-link>
        <nuxt-link to="/admin">管理台</nuxt-link>
      </nav>
      <footer>
        <button class="primary" @click="handleCta">{{ placeholders.HOMEPAGE_CTA }}</button>
        <button class="ghost" @click="toggleLogin">{{ isLoggedIn ? '注销' : placeholders.LOGIN_WITH_EMAIL }}</button>
        <button class="ghost" @click="toggleLogin">{{ placeholders.LOGIN_WITH_GOOGLE }}</button>
      </footer>
    </aside>
    <main>
      <nuxt />
    </main>
  </div>
</template>

<script>
export default {
  data () {
    return {
      isLoggedIn: false
    }
  },
  computed: {
    placeholders () {
      return this.$store.state.config.placeholders
    }
  },
  methods: {
    handleCta () {
      this.$router.push('/chat')
    },
    toggleLogin () {
      this.isLoggedIn = !this.isLoggedIn
    }
  }
}
</script>

<style scoped>
.layout {
  display: grid;
  grid-template-columns: 280px 1fr;
  min-height: 100vh;
}

.sidebar {
  background: rgba(17, 18, 28, 0.96);
  padding: 32px 24px;
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.sidebar h1 {
  margin: 0;
  font-size: 20px;
}

nav {
  display: grid;
  gap: 12px;
}

nav a {
  color: rgba(255, 255, 255, 0.72);
  font-size: 14px;
}

nav a.nuxt-link-exact-active {
  color: #fff;
  font-weight: 600;
}

footer {
  margin-top: auto;
  display: grid;
  gap: 12px;
}

main {
  background: #0f0f12;
}
</style>
