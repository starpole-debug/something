<template>
  <section class="page-shell login">
    <div class="card">
      <h2>登录 {{ placeholders.APP_NAME }}</h2>
      <p>选择方式登录，保持会话同步。</p>
      <button class="primary" @click="loginEmail">{{ placeholders.LOGIN_WITH_EMAIL }}</button>
      <button class="secondary" @click="loginGoogle">{{ placeholders.LOGIN_WITH_GOOGLE }}</button>
      <p class="fallback">{{ placeholders.FALLBACK_COPY }}</p>
    </div>
  </section>
</template>

<script>
export default {
  computed: {
    placeholders () {
      return this.$store.state.config.placeholders
    }
  },
  methods: {
    loginEmail () {
      this.$axios.post('/auth/email').then(() => this.$router.push('/'))
    },
    loginGoogle () {
      window.location.href = '/api/auth/google'
    }
  }
}
</script>

<style scoped>
.login {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 60vh;
}

.card {
  max-width: 360px;
  text-align: center;
  display: grid;
  gap: 16px;
  padding: 32px;
}

button.secondary {
  background: rgba(255, 255, 255, 0.12);
  border: none;
  color: #f5f5fa;
  padding: 12px 16px;
  border-radius: 12px;
}

.fallback {
  color: rgba(255, 255, 255, 0.48);
  font-size: 12px;
}
</style>
