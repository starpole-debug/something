<template>
  <section class="page-shell chat-session">
    <header class="section-title">
      <h2>{{ session.roleName }}</h2>
      <div class="modes">
        <button
          v-for="mode in modes"
          :key="mode.value"
          :class="{ active: session.mode === mode.value }"
          @click="switchMode(mode.value)"
        >
          {{ mode.label }}
        </button>
      </div>
    </header>
    <div class="layout">
      <main class="conversation card">
        <div class="messages">
          <message-bubble
            v-for="message in session.messages"
            :key="message.id"
            :variant="message.author === 'assistant' ? 'assistant' : 'user'"
            :author="message.authorLabel"
            :timestamp="message.timestamp"
            :body="message.html"
            :citations="message.citations"
          />
        </div>
        <next-actions :actions="session.nextActions" @select="handleAction" />
        <form class="composer" @submit.prevent="sendMessage">
          <textarea
            v-model="composer"
            rows="3"
            :placeholder="placeholders.EMPTY_CHAT_EXAMPLES || '输入你的问题或试试示例提问'"
          ></textarea>
          <div class="composer-actions">
            <div class="left">
              <button type="button" @click="openUpload">上传</button>
              <button type="button" @click="toggleMemory">记忆胶囊</button>
            </div>
            <div class="right">
              <button type="button" @click="stopStream" v-if="streaming">停止生成</button>
              <button class="primary" type="submit">发送</button>
            </div>
          </div>
        </form>
      </main>
      <aside class="side">
        <attachment-drawer :items="attachments" :parsing="parsing" @upload="openUpload" />
        <memory-capsules :capsules="capsules" :placeholders="placeholders" @manage="openMemory" @pin="pinCapsule" @forget="forgetCapsule" />
      </aside>
    </div>
  </section>
</template>

<script>
import MessageBubble from '~/components/Chat/MessageBubble.vue'
import NextActions from '~/components/Chat/NextActions.vue'
import AttachmentDrawer from '~/components/Chat/AttachmentDrawer.vue'
import MemoryCapsules from '~/components/Chat/MemoryCapsules.vue'
import { mockSession } from '~/utils/mockData'

export default {
  components: { MessageBubble, NextActions, AttachmentDrawer, MemoryCapsules },
  data () {
    return {
      session: {
        id: this.$route.params.id,
        roleName: '加载中…',
        mode: 'balanced',
        messages: [],
        nextActions: []
      },
      modes: [
        { value: 'balanced', label: '标准' },
        { value: 'creative', label: '创作' },
        { value: 'strict', label: '严谨' }
      ],
      composer: this.$route.query.prompt || '',
      streaming: false,
      attachments: [],
      parsing: null,
      capsules: []
    }
  },
  computed: {
    placeholders () {
      return this.$store.state.config.placeholders
    }
  },
  async mounted () {
    await this.bootstrapSession()
  },
  methods: {
    async bootstrapSession () {
      try {
        const { data } = await this.$axios.get(`/chat/sessions/${this.session.id}`)
        const fallback = mockSession(this.session.id)
        this.session = { ...fallback, ...data }
        this.attachments = data.attachments || fallback.attachments
        this.capsules = data.capsules || fallback.capsules
      } catch (error) {
        console.error('Failed to bootstrap session', error)
        this.session = mockSession(this.session.id)
        this.attachments = this.session.attachments
        this.capsules = this.session.capsules
      }
    },
    async sendMessage () {
      if (!this.composer.trim()) {
        return
      }
      const payload = { content: this.composer, mode: this.session.mode }
      this.composer = ''
      try {
        this.streaming = true
        const { data } = await this.$axios.post(`/chat/sessions/${this.session.id}/messages`, payload)
        this.session.messages.push(data)
      } catch (error) {
        console.error('Failed to send message', error)
      } finally {
        this.streaming = false
      }
    },
    stopStream () {
      this.streaming = false
    },
    handleAction (action) {
      this.composer = action.prefill
    },
    switchMode (mode) {
      this.session.mode = mode
    },
    openUpload () {
      // attach upload modal integration hook
    },
    toggleMemory () {
      // open memory management drawer
    },
    openMemory () {},
    pinCapsule () {},
    forgetCapsule () {}
  }
}
</script>

<style scoped>
.chat-session {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.layout {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 24px;
}

.conversation {
  display: flex;
  flex-direction: column;
  gap: 16px;
  height: calc(100vh - 220px);
}

.messages {
  flex: 1;
  overflow-y: auto;
  padding-right: 8px;
}

.composer {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

textarea {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  padding: 12px;
  color: #f5f5fa;
}

.composer-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.left,
.right {
  display: flex;
  gap: 12px;
}

button {
  background: rgba(255, 255, 255, 0.08);
  border: none;
  color: #f5f5fa;
  padding: 8px 14px;
  border-radius: 12px;
}

button.primary {
  background: var(--brand-color);
  color: #0f0f12;
}

.modes button {
  background: rgba(255, 255, 255, 0.08);
  border: none;
  color: #f5f5fa;
  padding: 6px 12px;
  border-radius: 999px;
}

.modes button.active {
  background: var(--brand-color);
  color: #0f0f12;
}

.side {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

@media (max-width: 1024px) {
  .layout {
    grid-template-columns: 1fr;
  }
}
</style>
