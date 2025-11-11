<template>
  <section class="empty-state card">
    <h3>{{ title }}</h3>
    <p>{{ message }}</p>
    <button v-if="action" class="primary" @click="$emit('action')">{{ action }}</button>
  </section>
</template>

<script>
export default {
  name: 'EmptyState',
  props: {
    title: {
      type: String,
      default: '暂无内容'
    },
    message: {
      type: String,
      default: '{{EMPTY_DISCOVER_HINT}}'
    },
    action: {
      type: String,
      default: null
    }
  }
}
</script>

<style scoped>
.empty-state {
  text-align: center;
  padding: 48px 24px;
}

h3 {
  margin-bottom: 12px;
}

p {
  color: rgba(255, 255, 255, 0.64);
  margin-bottom: 24px;
}

.primary {
  background: var(--brand-color);
  border: none;
  color: #0f0f12;
  padding: 12px 20px;
  border-radius: 12px;
  font-weight: 600;
}
</style>
