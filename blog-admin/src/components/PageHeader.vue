<script setup lang="ts">
defineProps<{
  title: string
  desc?: string
}>()
</script>

<template>
  <div class="page-header">
    <div class="ph-text">
      <h1 class="ph-title">{{ title }}</h1>
      <p v-if="desc" class="ph-desc">{{ desc }}</p>
    </div>
    <div class="ph-actions">
      <slot name="actions" />
    </div>
  </div>
</template>

<style scoped>
.page-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 20px;
  flex-wrap: wrap;
}

.ph-title {
  margin: 0;
  font-size: 22px;
  font-weight: 700;
  letter-spacing: -0.01em;
  color: #f4f6fa;
  display: flex;
  align-items: center;
  gap: 10px;
}

/* 标题前的荧光竖条，呼应侧边栏激活态 */
.ph-title::before {
  content: '';
  width: 4px;
  height: 20px;
  border-radius: 2px;
  background: linear-gradient(180deg, #c6f24e, #4ff0d0);
  box-shadow: 0 0 12px 1px rgba(198, 242, 78, 0.5);
}

.ph-desc {
  margin: 7px 0 0;
  font-size: 13.5px;
  color: #8b93a5;
  padding-left: 14px;
}

.ph-actions {
  display: flex;
  align-items: center;
  gap: 10px;
}

@media (max-width: 640px) {
  .ph-actions {
    width: 100%;
  }
}
</style>