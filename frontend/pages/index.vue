<template>
  <section class="page-shell">
    <hero-banner :placeholders="placeholders" @cta-click="handleCta" />

    <channel-tabs v-model="activeChannel" :placeholders="placeholders" />

    <filter-bar :filters="filters" @change="onFilterChange" />

    <section class="discover-grid">
      <transition-group name="fade" tag="div" class="grid roles" v-if="!loading && roles.length">
        <role-card
          v-for="role in roles"
          :key="role.id"
          :role="role"
          :placeholders="placeholders"
          @start="startChat"
          @view="viewRole"
          @favorite="favoriteRole"
          @prefill="prefillChat"
        />
      </transition-group>
      <div class="grid roles" v-else-if="loading">
        <role-skeleton v-for="n in 6" :key="n" />
      </div>
      <empty-state
        v-else
        :title="placeholders.EMPTY_DISCOVER_HINT || '暂无推荐'"
        :message="`试试调整筛选条件，或使用 ${placeholders.PREFILL_1 || '快捷开聊'} 立即开聊`"
        @action="resetFilters"
      />
    </section>
  </section>
</template>

<script>
import HeroBanner from '~/components/HeroBanner.vue'
import ChannelTabs from '~/components/ChannelTabs.vue'
import FilterBar from '~/components/FilterBar.vue'
import RoleCard from '~/components/RoleCard.vue'
import RoleSkeleton from '~/components/RoleSkeleton.vue'
import EmptyState from '~/components/EmptyState.vue'
import { mockRoles } from '~/utils/mockData'

export default {
  components: { HeroBanner, ChannelTabs, FilterBar, RoleCard, RoleSkeleton, EmptyState },
  data () {
    return {
      activeChannel: 'recommended',
      loading: true,
      roles: [],
      filters: []
    }
  },
  computed: {
    placeholders () {
      return this.$store.state.config.placeholders
    }
  },
  created () {
    this.filters = this.buildFilters()
  },
  mounted () {
    this.fetchRoles()
  },
  watch: {
    activeChannel () {
      this.fetchRoles()
    }
  },
  methods: {
    buildFilters () {
      const placeholders = this.placeholders
      return [
        {
          key: 'usage',
          label: '用途',
          value: 'all',
          options: [
            { label: '全部', value: 'all' },
            { label: '学习', value: 'learning' },
            { label: '写作', value: 'writing' },
            { label: '陪聊', value: 'companion' }
          ]
        },
        {
          key: 'tone',
          label: '语气',
          value: 'balanced',
          options: [
            { label: '温柔', value: 'soft' },
            { label: '幽默', value: 'humor' },
            { label: '专业', value: 'pro' },
            { label: '严谨', value: 'strict' }
          ]
        },
        {
          key: 'capability',
          label: '能力',
          value: 'all',
          options: [
            { label: '全部', value: 'all' },
            { label: placeholders.BADGE_RAG || 'RAG', value: 'rag' },
            { label: placeholders.BADGE_WEB || '联网', value: 'web' },
            { label: placeholders.BADGE_VISION || '图片', value: 'vision' },
            { label: placeholders.BADGE_MULTIAGENT || '多人卡', value: 'multi' }
          ]
        }
      ]
    },
    async fetchRoles () {
      this.loading = true
      try {
        const { data } = await this.$axios.get('/roles', {
          params: {
            channel: this.activeChannel,
            filters: this.filters.reduce((acc, filter) => ({ ...acc, [filter.key]: filter.value }), {})
          }
        })
        this.roles = data.items.length ? data.items : mockRoles()
      } catch (error) {
        console.error('Failed to load roles', error)
        this.roles = mockRoles()
      } finally {
        this.loading = false
      }
    },
    onFilterChange ({ key, value }) {
      this.filters = this.filters.map(filter => filter.key === key ? { ...filter, value } : filter)
      this.fetchRoles()
    },
    resetFilters () {
      this.filters = this.filters.map(filter => ({ ...filter, value: filter.options[0].value }))
      this.fetchRoles()
    },
    handleCta () {
      this.$router.push('/chat')
    },
    startChat (roleId) {
      this.$router.push(`/chat/${roleId}`)
    },
    viewRole (roleId) {
      this.$router.push(`/roles/${roleId}`)
    },
    favoriteRole (roleId) {
      this.$axios.post(`/roles/${roleId}/favorite`).catch(() => {})
    },
    prefillChat ({ roleId, prompt }) {
      this.$router.push({ path: `/chat/${roleId}`, query: { prompt } })
    }
  }
}
</script>

<style scoped>
.discover-grid {
  margin-top: 24px;
}

.fade-enter-active, .fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter, .fade-leave-to {
  opacity: 0;
}
</style>
