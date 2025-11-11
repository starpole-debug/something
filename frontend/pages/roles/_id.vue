<template>
  <section class="page-shell role-detail">
    <header class="header card">
      <div class="meta">
        <img :src="role.avatar" alt="avatar" class="avatar">
        <div>
          <h2>{{ role.name }}</h2>
          <p>{{ role.subtitle }}</p>
          <div class="badges">
            <span class="badge" v-for="badge in role.badges" :key="badge">{{ badge }}</span>
          </div>
        </div>
      </div>
      <div class="actions">
        <button class="ghost" @click="followAuthor">关注作者</button>
        <button class="secondary" @click="cloneRole">克隆</button>
        <button class="primary" @click="startChat">立即开聊</button>
      </div>
    </header>

    <section class="content">
      <article class="card">
        <h3>设定预览</h3>
        <p>{{ role.profile }}</p>
        <h4>示例对话</h4>
        <div class="examples">
          <pre>{{ role.examples }}</pre>
        </div>
      </article>
      <aside class="card">
        <h3>版本更新</h3>
        <ul class="changelog">
          <li v-for="item in role.changelog" :key="item.id">
            <strong>{{ item.version }}</strong>
            <span>{{ item.summary }}</span>
            <time>{{ item.date }}</time>
          </li>
        </ul>
        <h3>评价区</h3>
        <ul class="reviews">
          <li v-for="review in role.reviews" :key="review.id">
            <strong>{{ review.author }}</strong>
            <span class="rating">{{ review.rating }}/5</span>
            <p>{{ review.comment }}</p>
          </li>
        </ul>
      </aside>
    </section>
  </section>
</template>

<script>
export default {
  async asyncData ({ params, $axios }) {
    const { data } = await $axios.get(`/roles/${params.id}`)
    return { role: data }
  },
  data () {
    return {
      role: {
        badges: [],
        changelog: [],
        reviews: []
      }
    }
  },
  methods: {
    startChat () {
      this.$router.push(`/chat/${this.$route.params.id}`)
    },
    cloneRole () {
      this.$router.push(`/creator?clone=${this.$route.params.id}`)
    },
    followAuthor () {
      this.$axios.post(`/roles/${this.$route.params.id}/follow`).catch(() => {})
    }
  }
}
</script>

<style scoped>
.role-detail {
  display: flex;
  flex-direction: column;
  gap: 24px;
}

.header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 24px;
}

.meta {
  display: flex;
  gap: 16px;
  align-items: center;
}

.avatar {
  width: 80px;
  height: 80px;
  border-radius: 24px;
}

.actions {
  display: flex;
  gap: 12px;
}

.content {
  display: grid;
  grid-template-columns: 2fr 1fr;
  gap: 24px;
}

.examples {
  background: rgba(255, 255, 255, 0.04);
  border-radius: 12px;
  padding: 12px;
  margin-top: 12px;
}

pre {
  white-space: pre-wrap;
  font-family: inherit;
}

.changelog,
.reviews {
  list-style: none;
  padding: 0;
  margin: 0;
  display: grid;
  gap: 12px;
}

.rating {
  color: var(--brand-color);
}

@media (max-width: 1024px) {
  .content {
    grid-template-columns: 1fr;
  }

  .header {
    flex-direction: column;
    align-items: flex-start;
  }
}
</style>
