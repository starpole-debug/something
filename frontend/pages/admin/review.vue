<template>
  <section class="page-shell">
    <h2>审核队列</h2>
    <p>展示待审核角色、违规反馈、举报记录，支持批量操作与快速备注。</p>
    <empty-state title="暂无待审" message="当有新角色提交时将在此处出现。" />
  </section>
</template>

<script>
import EmptyState from '~/components/EmptyState.vue'

export default {
  components: { EmptyState }
}
</script>
