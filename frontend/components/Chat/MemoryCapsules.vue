<template>
  <aside class="memory-capsules card">
    <header>
      <h4>记忆胶囊</h4>
      <button @click="$emit('manage')">管理</button>
    </header>
    <ul v-if="capsules.length">
      <li v-for="capsule in capsules" :key="capsule.id">
        <div>
          <strong>{{ capsule.title }}</strong>
          <p>{{ capsule.summary }}</p>
        </div>
        <div class="actions">
          <button @click="$emit('pin', capsule.id)">固定</button>
          <button @click="$emit('forget', capsule.id)">忘记</button>
        </div>
      </li>
    </ul>
    <empty-state
      v-else
      :title="placeholders.EMPTY_CHAT_EXAMPLES || '记录偏好让角色更懂你'"
      :message="'记忆胶囊会在这里汇总，你可以随时固定或清空'"
    />
  </aside>
</template>

<script>
import EmptyState from '~/components/EmptyState.vue'

export default {
  name: 'MemoryCapsules',
  components: { EmptyState },
  props: {
    capsules: {
      type: Array,
      default: () => []
    },
    placeholders: {
      type: Object,
      default: () => ({})
    }
  }
}
</script>

<style scoped>
.memory-capsules {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: 420px;
  overflow-y: auto;
}

header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

ul {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

li {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  padding: 12px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.04);
}

p {
  margin: 4px 0 0;
  color: rgba(255, 255, 255, 0.56);
}

.actions {
  display: flex;
  gap: 6px;
}

button {
  background: transparent;
  border: 1px solid rgba(255, 255, 255, 0.12);
  color: #f5f5fa;
  border-radius: 8px;
  padding: 4px 8px;
  font-size: 12px;
}
</style>
