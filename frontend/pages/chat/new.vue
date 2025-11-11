<template>
  <section class="page-shell">
    <h2>准备好啦</h2>
    <p>向导参数已就绪，点击下方按钮进入会话。</p>
    <button class="primary" @click="launch">开启聊天</button>
  </section>
</template>

<script>
export default {
  methods: {
    launch () {
      this.$router.replace({ path: `/chat/${this.$route.query.role || 'draft'}`, query: this.$route.query })
    }
  }
}
</script>
