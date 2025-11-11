<template>
  <section class="page-shell chat-index">
    <header class="section-title">
      <h2>快速开聊</h2>
      <p>选择角色或粘贴资料，立即开启你的 AI 会话。</p>
    </header>
    <div class="wizard card">
      <form @submit.prevent="startFromWizard">
        <label>
          目的
          <select v-model="wizard.goal">
            <option value="learn">学习</option>
            <option value="write">写作</option>
            <option value="brainstorm">头脑风暴</option>
          </select>
        </label>
        <label>
          语气
          <select v-model="wizard.tone">
            <option value="warm">温柔</option>
            <option value="humor">幽默</option>
            <option value="formal">正式</option>
          </select>
        </label>
        <label>
          输出形式
          <select v-model="wizard.format">
            <option value="summary">摘要</option>
            <option value="outline">提纲</option>
            <option value="dialogue">对话</option>
          </select>
        </label>
        <label>
          上传资料
          <input type="file" multiple @change="handleUpload" />
        </label>
        <button class="primary" type="submit">开始聊天</button>
      </form>
    </div>
  </section>
</template>

<script>
export default {
  data () {
    return {
      wizard: {
        goal: 'learn',
        tone: 'warm',
        format: 'summary'
      }
    }
  },
  methods: {
    startFromWizard () {
      this.$router.push({
        path: '/chat/new',
        query: { ...this.wizard }
      })
    },
    handleUpload () {
      // stub for upload preview
    }
  }
}
</script>

<style scoped>
.chat-index {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.wizard {
  max-width: 480px;
}

form {
  display: grid;
  gap: 16px;
}

label {
  display: grid;
  gap: 8px;
}

select, input[type='file'] {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  padding: 10px 12px;
  color: #f5f5fa;
}
</style>
