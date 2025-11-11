<template>
  <section class="page-shell community">
    <header class="section-title">
      <h2>社区</h2>
      <button class="ghost" @click="startChallenge">发起挑战赛</button>
    </header>
    <div class="grid two-column">
      <article class="card">
        <h3>互动动态</h3>
        <ul>
          <li v-for="item in feed" :key="item.id">
            <strong>{{ item.actor }}</strong>
            <span>{{ item.action }}</span>
            <time>{{ item.time }}</time>
          </li>
        </ul>
      </article>
      <article class="card">
        <h3>克隆树</h3>
        <p>展示角色谱系，帮助追踪创作溯源。</p>
        <div class="clone-tree">{{ placeholders.APP_NAME }} 克隆网络</div>
      </article>
      <article class="card">
        <h3>主题合辑</h3>
        <ul>
          <li v-for="collection in collections" :key="collection.id">
            <strong>{{ collection.title }}</strong>
            <p>{{ collection.summary }}</p>
          </li>
        </ul>
      </article>
      <article class="card" v-if="toggles.enableChallenges">
        <h3>挑战赛</h3>
        <p>投稿、投票、榜单，一站搞定。</p>
        <button class="primary" @click="startChallenge">参与挑战</button>
      </article>
    </div>
  </section>
</template>

<script>
export default {
  data () {
    return {
      feed: [],
      collections: []
    }
  },
  computed: {
    placeholders () {
      return this.$store.state.config.placeholders
    },
    toggles () {
      return this.$store.state.config.toggles
    }
  },
  async mounted () {
    const { data } = await this.$axios.get('/community/feed')
    this.feed = data.feed
    this.collections = data.collections
  },
  methods: {
    startChallenge () {
      if (!this.toggles.enableChallenges) {
        alert('挑战功能暂未开放')
        return
      }
      this.$router.push('/community/challenges')
    }
  }
}
</script>

<style scoped>
.grid.two-column {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 24px;
}

ul {
  list-style: none;
  padding: 0;
  margin: 0;
  display: grid;
  gap: 12px;
}

li {
  background: rgba(255, 255, 255, 0.04);
  border-radius: 12px;
  padding: 12px;
}

.clone-tree {
  height: 240px;
  background: rgba(255, 255, 255, 0.08);
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: rgba(255, 255, 255, 0.56);
}
</style>
