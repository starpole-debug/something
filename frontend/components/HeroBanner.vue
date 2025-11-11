<template>
  <section class="hero-banner card">
    <div class="copy">
      <h1>{{ placeholders.HOMEPAGE_BANNER_TITLE }}</h1>
      <p>{{ placeholders.HOMEPAGE_BANNER_SUBTITLE }}</p>
      <div class="cta-group">
        <button class="primary" @click="$emit('cta-click', 'primary')">{{ placeholders.HOMEPAGE_CTA }}</button>
        <button class="ghost" @click="$emit('cta-click', 'secondary')">了解向导</button>
      </div>
    </div>
    <div class="visual">
      <slot>
        <div class="placeholder">{{ placeholders.APP_NAME }}</div>
      </slot>
    </div>
  </section>
</template>

<script>
export default {
  name: 'HeroBanner',
  props: {
    placeholders: {
      type: Object,
      default: () => ({})
    }
  }
}
</script>

<style scoped>
.hero-banner {
  display: grid;
  grid-template-columns: minmax(0, 1fr) minmax(0, 1fr);
  gap: 24px;
  align-items: center;
}

.copy h1 {
  font-size: 32px;
  margin-bottom: 12px;
}

.copy p {
  color: rgba(255, 255, 255, 0.72);
  margin-bottom: 24px;
}

.cta-group {
  display: flex;
  gap: 12px;
}

.primary {
  background: var(--brand-color);
  border: none;
  color: #0f0f12;
  padding: 12px 20px;
  border-radius: 12px;
  font-weight: 600;
}

.ghost {
  background: transparent;
  border: 1px solid rgba(255, 255, 255, 0.16);
  color: #f5f5fa;
  padding: 12px 20px;
  border-radius: 12px;
}

.visual {
  display: flex;
  align-items: center;
  justify-content: center;
}

.placeholder {
  width: 100%;
  height: 200px;
  background: rgba(255, 255, 255, 0.06);
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: rgba(255, 255, 255, 0.56);
}

@media (max-width: 1024px) {
  .hero-banner {
    grid-template-columns: 1fr;
  }
}
</style>
