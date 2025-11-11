<template>
  <article class="role-card card" @mouseenter="showPrefills = true" @mouseleave="showPrefills = false">
    <header class="role-header">
      <img :src="role.avatar" class="avatar" alt="role avatar">
      <div>
        <h3>{{ role.name }}</h3>
        <p>{{ role.subtitle }}</p>
      </div>
      <span v-if="role.badges && role.badges.length" class="badge" v-for="badge in role.badges" :key="badge">
        {{ badge }}
      </span>
    </header>

    <section class="role-body">
      <p class="description">{{ role.description }}</p>
      <ul class="metrics">
        <li><strong>{{ role.stats.sessions }}</strong><span>开聊</span></li>
        <li><strong>{{ role.stats.rating }}</strong><span>评分</span></li>
        <li><strong>{{ role.stats.trending }}</strong><span>热度</span></li>
      </ul>
    </section>

    <footer class="role-footer">
      <transition name="fade">
        <div v-if="showPrefills" class="prefills">
          <button @click="triggerPrefill(placeholders.PREFILL_1)">{{ placeholders.PREFILL_1 }}</button>
          <button @click="triggerPrefill(placeholders.PREFILL_2)">{{ placeholders.PREFILL_2 }}</button>
        </div>
      </transition>
      <div class="actions">
        <button class="ghost" @click="$emit('favorite', role.id)">收藏</button>
        <button class="secondary" @click="$emit('view', role.id)">详情</button>
        <button class="primary" @click="$emit('start', role.id)">开聊</button>
      </div>
    </footer>
  </article>
</template>

<script>
export default {
  name: 'RoleCard',
  props: {
    role: {
      type: Object,
      required: true
    },
    placeholders: {
      type: Object,
      default: () => ({})
    }
  },
  data () {
    return {
      showPrefills: false
    }
  },
  methods: {
    triggerPrefill (prefill) {
      this.$emit('prefill', { roleId: this.role.id, prompt: prefill })
    }
  }
}
</script>

<style scoped>
.role-card {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.role-header {
  display: flex;
  align-items: center;
  gap: 16px;
}

.role-header h3 {
  margin: 0;
  font-size: 18px;
}

.role-header p {
  margin: 4px 0 0;
  color: rgba(255, 255, 255, 0.64);
  font-size: 14px;
}

.avatar {
  width: 56px;
  height: 56px;
  border-radius: 16px;
  object-fit: cover;
}

.description {
  color: rgba(255, 255, 255, 0.72);
  margin: 0;
}

.metrics {
  display: flex;
  list-style: none;
  gap: 20px;
  padding: 0;
  margin: 12px 0 0;
}

.metrics li {
  display: flex;
  flex-direction: column;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.56);
}

.metrics strong {
  font-size: 16px;
  color: #fff;
}

.role-footer {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.prefills {
  display: flex;
  gap: 8px;
}

.prefills button {
  background: rgba(255, 255, 255, 0.08);
  border: none;
  color: #f6f6fa;
  padding: 6px 12px;
  border-radius: 999px;
  cursor: pointer;
}

.actions {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
}

button.primary {
  background: var(--brand-color);
  border: none;
  color: #0f0f12;
  padding: 10px 0;
  border-radius: 12px;
  font-weight: 600;
}

button.secondary {
  background: rgba(255, 255, 255, 0.12);
  border: none;
  color: #f5f5fa;
  padding: 10px 0;
  border-radius: 12px;
}

button.ghost {
  background: transparent;
  border: 1px solid rgba(255, 255, 255, 0.16);
  color: #f5f5fa;
  padding: 10px 0;
  border-radius: 12px;
}

.fade-enter-active, .fade-leave-active {
  transition: opacity 0.2s ease;
}

.fade-enter, .fade-leave-to {
  opacity: 0;
}
</style>
