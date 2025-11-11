<template>
  <div :class="['message-bubble', variant]">
    <div class="meta">
      <span class="author">{{ author }}</span>
      <span class="timestamp">{{ timestamp }}</span>
    </div>
    <div class="content" v-html="body"></div>
    <div v-if="citations && citations.length" class="citations">
      <span v-for="citation in citations" :key="citation.id" class="citation">
        {{ citation.title }}
      </span>
    </div>
  </div>
</template>

<script>
export default {
  name: 'MessageBubble',
  props: {
    variant: {
      type: String,
      default: 'user'
    },
    author: {
      type: String,
      default: 'You'
    },
    timestamp: {
      type: String,
      default: '刚刚'
    },
    body: {
      type: String,
      default: ''
    },
    citations: {
      type: Array,
      default: () => []
    }
  }
}
</script>

<style scoped>
.message-bubble {
  padding: 16px;
  border-radius: 18px;
  max-width: 70%;
  margin-bottom: 12px;
  position: relative;
}

.message-bubble.user {
  background: rgba(255, 255, 255, 0.08);
  margin-left: auto;
}

.message-bubble.assistant {
  background: rgba(36, 37, 54, 0.92);
  border: 1px solid rgba(255, 255, 255, 0.08);
}

.meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.48);
  margin-bottom: 8px;
}

.content {
  line-height: 1.6;
}

.citations {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  margin-top: 12px;
}

.citation {
  font-size: 12px;
  padding: 4px 8px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.08);
}
</style>
