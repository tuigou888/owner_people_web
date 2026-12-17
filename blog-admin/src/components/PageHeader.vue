<script setup lang="ts">
defineProps<{
  title: string
  desc?: string
}>()
</script>

<template>
  <div class="page-header">
    <div class="ph-text">
      <p class="ph-label"><span>▮</span> ADMIN_CONSOLE</p>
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

/* 与读者端 sec-label 一致的系统标签：粉色竖块 + 等宽字母 */
.ph-label {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 10px;
  font-family: var(--mono);
  font-size: 10.5px;
  letter-spacing: 0.22em;
  color: var(--faint);
}

.ph-label span {
  color: var(--pink);
}

.ph-title {
  margin: 0;
  font-size: 24px;
  font-weight: 800;
  letter-spacing: -0.02em;
  color: var(--fg-strong);
  display: flex;
  align-items: center;
  gap: 10px;
}

.ph-desc {
  margin: 7px 0 0;
  font-size: 13.5px;
  color: var(--muted);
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