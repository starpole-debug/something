<template>
  <section class="page-shell">
    <h2>推荐位配置</h2>
    <p>用于管理发现页推荐卡位与专题活动，支持拖拽排序与 A/B 测试占位。</p>
    <empty-state title="待接入内容" message="配置表单由后端返回 schema 渲染。" />
  </section>
</template>

<script>
import EmptyState from '~/components/EmptyState.vue'

export default {
  components: { EmptyState }
}
</script>
