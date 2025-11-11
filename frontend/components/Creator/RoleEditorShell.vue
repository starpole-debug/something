<template>
  <section class="role-editor">
    <header class="editor-header">
      <h2>角色编辑器</h2>
      <span class="version">版本：{{ currentVersion }}</span>
      <button class="primary" @click="$emit('publish')">提交审核</button>
    </header>
    <div class="editor-grid">
      <form @submit.prevent="$emit('save')">
        <label>
          角色名称
          <input type="text" :value="value.name" @input="update('name', $event.target.value)" />
        </label>
        <label>
          一句话简介
          <input type="text" :value="value.subtitle" @input="update('subtitle', $event.target.value)" />
        </label>
        <label>
          角色设定
          <textarea :value="value.profile" rows="6" @input="update('profile', $event.target.value)"></textarea>
        </label>
        <label>
          示例对话
          <textarea :value="value.examples" rows="6" @input="update('examples', $event.target.value)"></textarea>
        </label>
        <label>
          边界与免责声明
          <textarea :value="value.boundaries" rows="4" @input="update('boundaries', $event.target.value)"></textarea>
        </label>
        <div class="toggles">
          <label>
            <input type="checkbox" :checked="value.allowClone" @change="update('allowClone', $event.target.checked)" />
            允许克隆
          </label>
          <label>
            <input type="checkbox" :checked="value.listed" @change="update('listed', $event.target.checked)" />
            上架到发现页
          </label>
        </div>
      </form>
      <aside class="preview">
        <h3>沙盒试聊</h3>
        <p>用于验证设定的高亮区块，可接入真实模型或调用后端模拟。</p>
        <div class="sandbox-placeholder">
          {{ placeholders.PREFILL_3 }}
        </div>
      </aside>
    </div>
  </section>
</template>

<script>
export default {
  name: 'RoleEditorShell',
  props: {
    value: {
      type: Object,
      default: () => ({})
    },
    currentVersion: {
      type: String,
      default: 'v0.1-draft'
    },
    placeholders: {
      type: Object,
      default: () => ({})
    }
  },
  methods: {
    update (key, val) {
      this.$emit('input', { ...this.value, [key]: val })
    }
  }
}
</script>

<style scoped>
.role-editor {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.editor-header {
  display: flex;
  align-items: center;
  gap: 16px;
}

.version {
  color: rgba(255, 255, 255, 0.48);
}

.editor-grid {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 24px;
}

form {
  display: grid;
  gap: 16px;
}

label {
  display: flex;
  flex-direction: column;
  gap: 8px;
  font-size: 14px;
}

input, textarea {
  background: rgba(255, 255, 255, 0.04);
  border: 1px solid rgba(255, 255, 255, 0.12);
  border-radius: 12px;
  padding: 12px;
  color: #f5f5fa;
}

.toggles {
  display: flex;
  gap: 24px;
}

.preview {
  background: rgba(255, 255, 255, 0.04);
  border-radius: 16px;
  padding: 24px;
}

.sandbox-placeholder {
  background: rgba(255, 255, 255, 0.08);
  padding: 16px;
  border-radius: 12px;
  margin-top: 16px;
  color: rgba(255, 255, 255, 0.64);
}

button.primary {
  margin-left: auto;
  background: var(--brand-color);
  border: none;
  color: #0f0f12;
  padding: 10px 20px;
  border-radius: 12px;
  font-weight: 600;
}

@media (max-width: 1024px) {
  .editor-grid {
    grid-template-columns: 1fr;
  }
}
</style>
