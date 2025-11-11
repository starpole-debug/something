<template>
  <section class="page-shell">
    <header class="section-title">
      <h2>搜索</h2>
      <input
        v-model="keyword"
        @keyup.enter="performSearch"
        type="search"
        placeholder="输入角色、作者或话题"
      />
    </header>
    <div class="search-layout">
      <aside class="filters card">
        <h3>筛选</h3>
        <div class="group" v-for="filter in filters" :key="filter.key">
          <label>{{ filter.label }}</label>
          <select v-model="filter.value" @change="performSearch">
            <option v-for="option in filter.options" :key="option.value" :value="option.value">
              {{ option.label }}
            </option>
          </select>
        </div>
        <button class="ghost" @click="resetFilters">重置</button>
      </aside>
      <main class="results">
        <p v-if="loading">加载中...</p>
        <template v-else>
          <div class="tabs">
            <button
              v-for="tab in tabs"
              :key="tab.key"
              :class="{ active: tab.key === activeTab }"
              @click="activeTab = tab.key"
            >
              {{ tab.label }}
            </button>
          </div>
          <section v-if="results[activeTab] && results[activeTab].length" class="grid roles">
            <role-card
              v-for="role in results[activeTab]"
              :key="role.id"
              :role="role"
              :placeholders="placeholders"
              @view="viewRole"
              @start="startChat"
            />
          </section>
          <empty-state v-else title="无搜索结果" message="尝试换个关键词，或前往发现页看看热度角色" />
        </template>
      </main>
    </div>
  </section>
</template>

<script>
import RoleCard from '~/components/RoleCard.vue'
import EmptyState from '~/components/EmptyState.vue'
import { mockRoles } from '~/utils/mockData'

export default {
  components: { RoleCard, EmptyState },
  data () {
    return {
      keyword: '',
      loading: false,
      activeTab: 'roles',
      tabs: [
        { key: 'roles', label: '角色' },
        { key: 'authors', label: '作者' },
        { key: 'topics', label: '话题' }
      ],
      filters: [],
      results: {
        roles: [],
        authors: [],
        topics: []
      }
    }
  },
  computed: {
    placeholders () {
      return this.$store.state.config.placeholders
    }
  },
  created () {
    const placeholders = this.placeholders
    this.filters = [
      {
        key: 'capability',
        label: '能力',
        value: 'all',
        options: [
          { label: '全部', value: 'all' },
          { label: placeholders.BADGE_RAG || 'RAG', value: 'rag' },
          { label: placeholders.BADGE_WEB || '联网', value: 'web' },
          { label: placeholders.BADGE_VISION || '图片', value: 'vision' }
        ]
      },
      {
        key: 'price',
        label: '价格',
        value: 'all',
        options: [
          { label: '不限', value: 'all' },
          { label: '免费', value: 'free' },
          { label: '付费', value: 'paid' }
        ]
      }
    ]
  },
  methods: {
    async performSearch () {
      this.loading = true
      try {
        const { data } = await this.$axios.get('/search', {
          params: {
            q: this.keyword,
            filters: this.filters.reduce((acc, filter) => ({ ...acc, [filter.key]: filter.value }), {})
          }
        })
        this.results = {
          roles: data.roles.length ? data.roles : mockRoles(),
          authors: data.authors,
          topics: data.topics
        }
      } catch (error) {
        console.error('Search failed', error)
        this.results = {
          roles: mockRoles(),
          authors: [],
          topics: []
        }
      } finally {
        this.loading = false
      }
    },
    resetFilters () {
      this.filters = this.filters.map(filter => ({ ...filter, value: filter.options[0].value }))
      this.performSearch()
    },
    viewRole (roleId) {
      this.$router.push(`/roles/${roleId}`)
    },
    startChat (roleId) {
      this.$router.push(`/chat/${roleId}`)
    }
  }
}
</script>

<style scoped>
.section-title input {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  color: #f5f5fa;
  padding: 10px 16px;
  width: 320px;
}

.search-layout {
  display: grid;
  grid-template-columns: 240px 1fr;
  gap: 24px;
  margin-top: 24px;
}

.filters {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.group {
  display: grid;
  gap: 8px;
}

select {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 8px;
  padding: 8px;
  color: #f5f5fa;
}

.tabs {
  display: flex;
  gap: 12px;
  margin-bottom: 16px;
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
  font-weight: 600;
}

@media (max-width: 1024px) {
  .search-layout {
    grid-template-columns: 1fr;
  }
}
</style>
