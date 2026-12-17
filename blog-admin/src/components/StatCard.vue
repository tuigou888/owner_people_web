<script setup lang="ts">
withDefaults(
  defineProps<{
    icon: string
    label: string
    value: string | number
    hint?: string
    tone?: 'accent' | 'aqua' | 'pink' | 'warn'
  }>(),
  { tone: 'accent' },
)
</script>

<template>
 <div class="stat-card" :class="`tone-${tone}`">
    <div class="sc-icon">
      <el-icon><component :is="icon" /></el-icon>
    </div>
    <div class="sc-body">
      <p class="sc-label">{{ label }}</p>
      <p class="sc-value num">{{ value }}</p>
      <p v-if="hint" class="sc-hint">{{ hint }}</p>
    </div>
    <!-- 角落装饰光斑 -->
    <span class="sc-spark" />
  </div>
</template>

<style scoped>
.stat-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px 22px;
  border-radius: var(--admin-radius);
  border: 1px solid rgba(255, 255, 255, 0.08);
  background: linear-gradient(180deg, rgba(255, 255, 255, 0.04), rgba(255, 255, 255, 0.012));
  overflow: hidden;
  transition: transform 0.25s var(--admin-ease), border-color 0.25s;
}

.stat-card:hover {
  transform: translateY(-3px);
  border-color: rgba(255, 255, 255, 0.16);
}

.sc-icon {
  flex: 0 0 50px;
  width: 50px;
  height: 50px;
  display: grid;
  place-items: center;
  border-radius: 14px;
  font-size: 24px;
}

.tone-accent .sc-icon {
  color: #c6f24e;
  background: rgba(198, 242, 78, 0.12);
  box-shadow: inset 0 0 0 1px rgba(198, 242, 78, 0.2);
}

.tone-aqua .sc-icon {
  color: #4ff0d0;
  background: rgba(79, 240, 208, 0.12);
  box-shadow: inset 0 0 0 1px rgba(79, 240, 208, 0.2);
}

.tone-pink .sc-icon {
  color: #ff2d78;
  background: rgba(255, 45, 120, 0.12);
  box-shadow: inset 0 0 0 1px rgba(255, 45, 120, 0.2);
}

.tone-warn .sc-icon {
  color: #e6a23c;
  background: rgba(230, 162, 60, 0.12);
  box-shadow: inset 0 0 0 1px rgba(230, 162, 60, 0.2);
}

.sc-body {
  min-width: 0;
}

.sc-label {
  margin: 0;
  font-size: 13px;
  color: #8b93a5;
  letter-spacing: 0.02em;
}

.sc-value {
  margin: 5px 0 0;
  font-size: 27px;
  font-weight: 700;
  line-height: 1.1;
  color: #f4f6fa;
  letter-spacing: -0.01em;
}

.sc-hint {
  margin: 6px 0 0;
  font-size: 12px;
  color: #6d7484;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 角落光斑装饰 */
.sc-spark {
  position: absolute;
  top: -30px;
  right: -30px;
  width: 90px;
  height: 90px;
  border-radius: 50%;
  filter: blur(26px);
  opacity: 0.5;
  pointer-events: none;
}

.tone-accent .sc-spark { background: rgba(198, 242, 78, 0.5); }
.tone-aqua .sc-spark { background: rgba(79, 240, 208, 0.45); }
.tone-pink .sc-spark { background: rgba(255, 45, 120, 0.4); }
.tone-warn .sc-spark { background: rgba(230, 162, 60, 0.4); }
</style>