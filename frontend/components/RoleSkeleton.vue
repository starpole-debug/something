<template>
  <div class="role-skeleton card">
    <div class="header">
      <div class="avatar skeleton"></div>
      <div class="text">
        <div class="line skeleton"></div>
        <div class="line skeleton short"></div>
      </div>
    </div>
    <div class="body">
      <div class="line skeleton"></div>
      <div class="line skeleton"></div>
      <div class="line skeleton short"></div>
    </div>
    <div class="footer">
      <div class="pill skeleton"></div>
      <div class="pill skeleton"></div>
      <div class="pill skeleton"></div>
    </div>
  </div>
</template>

<script>
export default {
  name: 'RoleSkeleton'
}
</script>

<style scoped>
.role-skeleton {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.header {
  display: flex;
  gap: 16px;
}

.avatar {
  width: 56px;
  height: 56px;
  border-radius: 16px;
}

.text {
  flex: 1;
}

.line {
  height: 12px;
  margin-bottom: 8px;
  border-radius: 999px;
}

.short {
  width: 60%;
}

.body .line:last-child {
  margin-bottom: 0;
}

.footer {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 8px;
}

.pill {
  height: 32px;
  border-radius: 12px;
}
</style>
