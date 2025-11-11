<template>
  <section class="page-shell">
    <h2>打赏创作者</h2>
    <p>选择你想支持的角色，附上祝福语即可完成打赏。</p>
    <empty-state title="尚未配置" message="可在此对接支付系统或钱包。" />
  </section>
</template>

<script>
import EmptyState from '~/components/EmptyState.vue'

export default {
  components: { EmptyState }
}
</script>
