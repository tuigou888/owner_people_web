<script setup lang="ts">
import PageHeader from '../components/PageHeader.vue'
</script>

<template>
  <div class="not-found">
    <PageHeader title="页面不存在" desc="你访问的页面可能已删除，或链接地址有误" />
    <div class="nf-card glass-panel">
      <p class="nf-code">404</p>
      <p class="nf-text">未找到对应的管理端页面。</p>
      <router-link to="/dashboard" class="nf-link">← 返回数据看板</router-link>
    </div>
  </div>
</template>

<style scoped>
.not-found {
  max-width: 720px;
  margin: 0 auto;
}
.nf-card {
  padding: 40px 28px;
  text-align: center;
}
.nf-code {
  margin: 0;
  font-family: var(--mono);
  font-size: 56px;
  font-weight: 800;
  color: var(--accent);
  letter-spacing: 0.08em;
}
.nf-text {
  margin: 10px 0 22px;
  color: var(--muted);
  font-size: 14px;
}
.nf-link {
  display: inline-block;
  padding: 8px 18px;
  border: 1px solid var(--border-strong);
  border-radius: 8px;
  color: var(--fg);
  font-size: 13px;
  transition: border-color 0.2s, color 0.2s;
}
.nf-link:hover {
  border-color: var(--accent);
  color: var(--accent);
}
</style>
