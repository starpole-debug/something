<template>
  <section class="page-shell notifications">
    <header class="section-title">
      <h2>通知中心</h2>
      <div class="tabs">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          :class="{ active: activeTab === tab.key }"
          @click="activeTab = tab.key"
        >
          {{ tab.label }}
        </button>
      </div>
    </header>
    <div class="card">
      <ul>
        <li v-for="item in filtered" :key="item.id">
          <strong>{{ item.title }}</strong>
          <p>{{ item.body }}</p>
          <time>{{ item.time }}</time>
        </li>
      </ul>
      <empty-state v-if="!filtered.length" title="暂无通知" message="完成任务或关注作者即可收到提醒" />
    </div>
  </section>
</template>

<script>
import EmptyState from '~/components/EmptyState.vue'

export default {
  components: { EmptyState },
  data () {
    return {
      activeTab: 'system',
      tabs: [
        { key: 'system', label: '系统' },
        { key: 'creator', label: '创作者更新' },
        { key: 'comments', label: '评论与回复' },
        { key: 'events', label: '活动与专题' },
        { key: 'tasks', label: '任务完成' }
      ],
      notifications: []
    }
  },
  computed: {
    filtered () {
      return this.notifications.filter(item => item.category === this.activeTab)
    }
  },
  async mounted () {
    const { data } = await this.$axios.get('/notifications')
    this.notifications = data.items
  }
}
</script>

<style scoped>
.tabs {
  display: flex;
  gap: 12px;
}

.tabs button {
  background: rgba(255, 255, 255, 0.08);
  border: none;
  color: #f5f5fa;
  padding: 8px 16px;
  border-radius: 999px;
}

.tabs button.active {
  background: var(--brand-color);
  color: #0f0f12;
}

ul {
  list-style: none;
  padding: 0;
  margin: 0;
  display: grid;
  gap: 12px;
}

li {
  background: rgba(255, 255, 255, 0.04);
  border-radius: 12px;
  padding: 12px;
}

p {
  color: rgba(255, 255, 255, 0.64);
  margin: 4px 0 0;
}
</style>
