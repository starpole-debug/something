<template>
  <div class="next-actions card">
    <h4>下一步建议</h4>
    <div class="chips">
      <button v-for="action in actions" :key="action.id" @click="$emit('select', action)">
        {{ action.label }}
      </button>
    </div>
  </div>
</template>

<script>
export default {
  name: 'NextActions',
  props: {
    actions: {
      type: Array,
      default: () => []
    }
  }
}
</script>

<style scoped>
.next-actions {
  margin-top: 12px;
  padding: 16px;
}

h4 {
  margin: 0 0 12px;
}

.chips {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

button {
  background: rgba(255, 255, 255, 0.08);
  border: none;
  color: #f5f5fa;
  padding: 8px 12px;
  border-radius: 999px;
  font-size: 13px;
}
</style>
