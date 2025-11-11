<template>
  <section class="page-shell">
    <h2>挑战赛</h2>
    <p>此页面展示投稿、投票、榜单等挑战赛流程，占位等待后端数据。</p>
    <empty-state title="敬请期待" message="挑战赛即将上线，敬请关注。" />
  </section>
</template>

<script>
import EmptyState from '~/components/EmptyState.vue'

export default {
  components: { EmptyState }
}
</script>
