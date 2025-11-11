<template>
  <section class="filter-bar card">
    <div class="filter-group" v-for="filter in filters" :key="filter.key">
      <label>{{ filter.label }}</label>
      <div class="options">
        <button
          v-for="option in filter.options"
          :key="option.value"
          :class="['option', { active: option.value === filter.value } ]"
          @click="$emit('change', { key: filter.key, value: option.value })"
        >
          {{ option.label }}
        </button>
      </div>
    </div>
  </section>
</template>

<script>
export default {
  name: 'FilterBar',
  props: {
    filters: {
      type: Array,
      default: () => []
    }
  }
}
</script>

<style scoped>
.filter-bar {
  display: flex;
  gap: 16px;
  overflow-x: auto;
}

.filter-group {
  min-width: 160px;
}

label {
  display: block;
  margin-bottom: 8px;
  font-size: 12px;
  text-transform: uppercase;
  color: rgba(255, 255, 255, 0.48);
}

.options {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.option {
  padding: 6px 12px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.08);
  border: none;
  color: #f5f5fa;
  font-size: 13px;
}

.option.active {
  background: var(--brand-color);
  color: #0f0f12;
  font-weight: 600;
}
</style>
