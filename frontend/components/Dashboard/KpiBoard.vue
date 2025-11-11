<template>
  <section class="kpi-board card">
    <header>
      <h3>KPI 看板</h3>
      <p>追踪核心指标，如转化率、跑题反馈与引用命中率。</p>
    </header>
    <div class="kpi-grid">
      <div v-for="item in items" :key="item.key" class="kpi-tile">
        <span class="label">{{ item.label }}</span>
        <strong>{{ item.value }}</strong>
        <span class="target">目标：{{ item.target }}</span>
      </div>
    </div>
  </section>
</template>

<script>
export default {
  name: 'KpiBoard',
  props: {
    items: {
      type: Array,
      default: () => []
    }
  }
}
</script>

<style scoped>
.kpi-board {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

header p {
  color: rgba(255, 255, 255, 0.64);
  margin: 0;
}

.kpi-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 16px;
}

.kpi-tile {
  background: rgba(255, 255, 255, 0.04);
  border-radius: 12px;
  padding: 16px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.label {
  font-size: 12px;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.56);
}

strong {
  font-size: 24px;
}

.target {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.48);
}
</style>
