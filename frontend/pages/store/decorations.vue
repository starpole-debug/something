<template>
  <section class="page-shell">
    <h2>装饰商店</h2>
    <p>选择头像框、聊天气泡、聊天背景，个性化你的空间。</p>
    <empty-state title="占位数据" message="等待后端提供装饰清单。" />
  </section>
</template>

<script>
import EmptyState from '~/components/EmptyState.vue'

export default {
  components: { EmptyState }
}
</script>
