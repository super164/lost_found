<template>
  <el-card class="card" @click="$emit('click')">
    <div class="title">{{ item.title }}</div>
    <div class="meta">类型：{{ item.type }} | 时间：{{ item.time }}</div>
    <div class="desc">{{ item.desc }}</div>
    <div class="actions">
      <slot name="actions"></slot>
    </div>
  </el-card>
</template>

<script>
export default {
  props: {
    item: { type: Object, required: true }
  }
}
</script>

<style scoped>
.card {
  cursor: pointer;
  border-radius: var(--radius);
}
.title {
  font-size: 18px;
  font-weight: 600;
}
.meta {
  color: #666;
  margin: 6px 0;
}
.desc {
  color: #333;
}
.actions {
  margin-top: 8px;
  display: flex;
  gap: 8px;
}
@media (max-width: 768px) {
  .title {
    font-size: 16px;
  }
}
</style>
