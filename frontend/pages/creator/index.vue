<template>
  <section class="page-shell creator-center">
    <header class="section-title">
      <h2>创作者中心</h2>
      <button class="ghost" @click="createRole">新建角色</button>
    </header>
    <div class="layout">
      <aside class="card">
        <h3>角色列表</h3>
        <ul>
          <li v-for="role in roles" :key="role.id" @click="selectRole(role)" :class="{ active: role.id === selected?.id }">
            <div>
              <strong>{{ role.name }}</strong>
              <p>{{ role.status }}</p>
            </div>
            <span>{{ role.updatedAt }}</span>
          </li>
        </ul>
      </aside>
      <role-editor-shell
        v-model="editorState"
        :current-version="selected?.version || 'v0.1-draft'"
        :placeholders="placeholders"
        @publish="publishRole"
      />
    </div>
  </section>
</template>

<script>
import RoleEditorShell from '~/components/Creator/RoleEditorShell.vue'

export default {
  components: { RoleEditorShell },
  data () {
    return {
      roles: [],
      selected: null,
      editorState: {}
    }
  },
  computed: {
    placeholders () {
      return this.$store.state.config.placeholders
    }
  },
  async mounted () {
    await this.fetchRoles()
    if (this.$route.query.clone) {
      this.cloneFrom(this.$route.query.clone)
    }
  },
  methods: {
    async fetchRoles () {
      const { data } = await this.$axios.get('/creator/roles')
      this.roles = data.items
      this.selected = this.roles[0] || null
      if (this.selected) {
        this.editorState = { ...this.selected }
      }
    },
    selectRole (role) {
      this.selected = role
      this.editorState = { ...role }
    },
    createRole () {
      this.selected = null
      this.editorState = {
        name: '',
        subtitle: '',
        profile: '',
        examples: '',
        boundaries: '',
        allowClone: true,
        listed: true
      }
    },
    async publishRole () {
      if (this.selected && this.selected.id) {
        await this.$axios.put(`/creator/roles/${this.selected.id}`, this.editorState)
      } else {
        const { data } = await this.$axios.post('/creator/roles', this.editorState)
        this.roles.unshift(data)
        this.selected = data
      }
    },
    async cloneFrom (roleId) {
      const { data } = await this.$axios.post(`/roles/${roleId}/clone`)
      this.createRole()
      this.editorState = { ...data, name: `${data.name} 克隆`, listed: false }
    }
  }
}
</script>

<style scoped>
.creator-center {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.layout {
  display: grid;
  grid-template-columns: 300px 1fr;
  gap: 24px;
}

aside {
  max-height: 640px;
  overflow-y: auto;
}

ul {
  list-style: none;
  padding: 0;
  margin: 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
}

li {
  display: flex;
  justify-content: space-between;
  padding: 12px;
  border-radius: 12px;
  background: rgba(255, 255, 255, 0.04);
  cursor: pointer;
}

li.active {
  border: 1px solid var(--brand-color);
}

p {
  margin: 4px 0 0;
  color: rgba(255, 255, 255, 0.56);
}

@media (max-width: 1024px) {
  .layout {
    grid-template-columns: 1fr;
  }
}
</style>
