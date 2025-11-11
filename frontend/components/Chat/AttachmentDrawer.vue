<template>
  <aside class="attachment-drawer card">
    <header>
      <h4>资料抽屉</h4>
      <button @click="$emit('upload')">上传</button>
    </header>
    <div class="progress" v-if="parsing">
      <span>解析中… {{ parsing.progress }}%</span>
    </div>
    <ul>
      <li v-for="item in items" :key="item.id">
        <div>
          <strong>{{ item.title }}</strong>
          <p>{{ item.description }}</p>
        </div>
        <span class="badge">{{ item.type }}</span>
      </li>
    </ul>
    <empty-state
      v-if="!items.length"
      title="暂无资料"
      :message="emptyMessage"
    />
  </aside>
</template>

<script>
import EmptyState from '~/components/EmptyState.vue'

export default {
  name: 'AttachmentDrawer',
  components: { EmptyState },
  props: {
    items: {
      type: Array,
      default: () => []
    },
    parsing: {
      type: Object,
      default: null
    },
    emptyMessage: {
      type: String,
      default: '上传文档、图片或链接，回答可引用片段'
    }
  }
}
</script>

<style scoped>
.attachment-drawer {
  display: flex;
  flex-direction: column;
  gap: 12px;
  max-height: 480px;
  overflow-y: auto;
}

header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.progress {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.56);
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

.badge {
  align-self: flex-start;
  background: rgba(255, 255, 255, 0.08);
  border-radius: 999px;
  padding: 4px 8px;
  font-size: 12px;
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
