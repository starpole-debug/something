<template>
  <section class="page-shell admin">
    <header class="section-title">
      <h2>管理台（前端视角）</h2>
      <button class="ghost" @click="reviewQueue">审核队列</button>
    </header>
    <div class="grid two">
      <kpi-board :items="kpiItems" />
      <article class="card">
        <h3>推荐位配置</h3>
        <p>自助调整发现页推荐、专题与活动排序。</p>
        <button class="primary" @click="openPlacement">进入配置</button>
      </article>
      <article class="card">
        <h3>角色审核</h3>
        <ul>
          <li v-for="item in moderation" :key="item.id">
            <strong>{{ item.role }}</strong>
            <p>{{ item.reason }}</p>
            <div class="actions">
              <button @click="approve(item)">通过</button>
              <button @click="reject(item)">驳回</button>
            </div>
          </li>
        </ul>
      </article>
    </div>
  </section>
</template>

<script>
import KpiBoard from '~/components/Dashboard/KpiBoard.vue'

export default {
  components: { KpiBoard },
  data () {
    return {
      kpiItems: [],
      moderation: []
    }
  },
  async mounted () {
    const { data } = await this.$axios.get('/admin/overview')
    this.kpiItems = data.kpis
    this.moderation = data.pending
  },
  methods: {
    reviewQueue () {
      this.$router.push('/admin/review')
    },
    openPlacement () {
      this.$router.push('/admin/placements')
    },
    approve (item) {
      this.$axios.post(`/admin/roles/${item.id}/approve`).then(() => {
        this.moderation = this.moderation.filter(entry => entry.id !== item.id)
      })
    },
    reject (item) {
      this.$axios.post(`/admin/roles/${item.id}/reject`).then(() => {
        this.moderation = this.moderation.filter(entry => entry.id !== item.id)
      })
    }
  }
}
</script>

<style scoped>
.grid.two {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 24px;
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

.actions {
  display: flex;
  gap: 12px;
  margin-top: 12px;
}
</style>
