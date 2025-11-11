<template>
  <section class="page-shell store">
    <header class="section-title">
      <h2>商店</h2>
      <p>购买会员、代币或装饰，解锁更多权益。</p>
    </header>
    <div class="grid three">
      <article class="card" v-for="plan in plans" :key="plan.id">
        <h3>{{ plan.name }}</h3>
        <p>{{ plan.description }}</p>
        <ul>
          <li v-for="perk in plan.perks" :key="perk">{{ perk }}</li>
        </ul>
        <button class="primary" @click="purchase(plan)">{{ plan.cta }}</button>
      </article>
    </div>
    <section class="card">
      <h3>装饰 & 打赏</h3>
      <p>个性化你的对话体验，并支持你喜欢的创作者。</p>
      <button class="ghost" @click="openDecorations">浏览装饰</button>
      <button class="secondary" @click="tipCreator">立即打赏</button>
    </section>
  </section>
</template>

<script>
export default {
  data () {
    return {
      plans: []
    }
  },
  computed: {
    placeholders () {
      return this.$store.state.config.placeholders
    }
  },
  async mounted () {
    const { data } = await this.$axios.get('/store/plans')
    this.plans = data.plans.length ? data.plans : this.getFallbackPlans()
  },
  methods: {
    getFallbackPlans () {
      return [
        {
          id: 'free',
          name: this.placeholders.PLAN_NAME_FREE,
          description: '基础聊天配额，体验核心功能',
          perks: ['每日 10 次开聊', 'RAG 上传 3 篇'],
          cta: '保持免费'
        },
        {
          id: 'standard',
          name: this.placeholders.PLAN_NAME_STANDARD,
          description: '更长会话、更快响应',
          perks: ['无限会话记录', '优先引用生成'],
          cta: '升级'
        },
        {
          id: 'premium',
          name: this.placeholders.PLAN_NAME_PREMIUM,
          description: '旗舰体验，包含 {{TOKEN_PACK_LABELS}}',
          perks: ['多模型切换', '多角色协作', '高级图像理解'],
          cta: '立即解锁'
        }
      ]
    },
    purchase (plan) {
      this.$axios.post('/store/checkout', { planId: plan.id }).catch(() => {})
    },
    openDecorations () {
      this.$router.push('/store/decorations')
    },
    tipCreator () {
      this.$router.push('/store/tips')
    }
  }
}
</script>

<style scoped>
.grid.three {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 24px;
}

ul {
  list-style: none;
  padding: 0;
  margin: 12px 0;
  display: grid;
  gap: 8px;
}

button.secondary {
  background: rgba(255, 255, 255, 0.12);
  border: none;
  color: #f5f5fa;
  padding: 10px 16px;
  border-radius: 12px;
}
</style>
