<template>
  <nav class="channel-tabs">
    <button
      v-for="channel in channels"
      :key="channel.key"
      :class="['channel-tab', { active: channel.key === value }]"
      @click="$emit('input', channel.key)"
    >
      {{ channel.label }}
    </button>
  </nav>
</template>

<script>
export default {
  name: 'ChannelTabs',
  props: {
    value: {
      type: String,
      default: 'recommended'
    },
    placeholders: {
      type: Object,
      default: () => ({})
    }
  },
  computed: {
    channels () {
      return [
        { key: 'recommended', label: this.placeholders.CHANNEL_RECOMMENDED || '推荐' },
        { key: 'trending', label: this.placeholders.CHANNEL_TRENDING || '趋势' },
        { key: 'editor', label: this.placeholders.CHANNEL_EDITOR_PICK || '编辑精选' },
        { key: 'following', label: this.placeholders.CHANNEL_FOLLOWING || '关注' },
        { key: 'all', label: this.placeholders.CHANNEL_ALL || '全部' },
        { key: 'events', label: this.placeholders.CHANNEL_EVENTS || '专题活动' }
      ]
    }
  }
}
</script>

<style scoped>
.channel-tabs {
  display: flex;
  gap: 12px;
  padding: 12px 0;
}

.channel-tab {
  padding: 8px 16px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.08);
  border: none;
  color: #f3f3f6;
  cursor: pointer;
  font-size: 14px;
}

.channel-tab.active {
  background: var(--brand-color);
  color: #0f0f12;
  font-weight: 600;
}
</style>
