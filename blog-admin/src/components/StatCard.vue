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
      <p class="sc-label">
        <span class="sc-mark">//</span>
        {{ label }}
      </p>
      <p class="sc-value num">{{ value }}</p>
      <p v-if="hint" class="sc-hint">{{ hint }}</p>
    </div>
  </div>
</template>

<style scoped>
/* 切角霓虹面板：与读者端能力卡/文档卡同款剪角与网格质感 */
.stat-card {
  position: relative;
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px 22px;
  border: 1px solid var(--border);
  border-radius: 0;
  clip-path: polygon(
    var(--corner-cut) 0,
    100% 0,
    100% calc(100% - var(--corner-cut)),
    calc(100% - var(--corner-cut)) 100%,
    0 100%,
    0 var(--corner-cut)
  );
  background: var(--card-grad);
  overflow: hidden;
  transition: transform 0.3s var(--admin-ease), border-color 0.3s, box-shadow 0.3s;
}

.stat-card::after {
  content: '//';
  position: absolute;
  right: 12px;
  top: 9px;
  font-family: var(--mono);
  font-size: 10px;
  color: var(--faint);
  opacity: 0.6;
}

.stat-card:hover {
  transform: translateY(-2px);
  border-color: var(--accent-a32);
  box-shadow: 0 0 24px var(--accent-a16), inset 0 0 24px var(--accent-a04);
}

.sc-icon {
  flex: 0 0 46px;
  width: 46px;
  height: 46px;
  display: grid;
  place-items: center;
  border-radius: 0;
  font-size: 22px;
  clip-path: polygon(
    var(--corner-cut-sm) 0,
    100% 0,
    100% calc(100% - var(--corner-cut-sm)),
    calc(100% - var(--corner-cut-sm)) 100%,
    0 100%,
    0 var(--corner-cut-sm)
  );
}

.tone-accent .sc-icon {
  color: var(--accent);
  background: var(--accent-a12);
  box-shadow: inset 0 0 0 1px var(--accent-a25);
}

.tone-aqua .sc-icon {
  color: var(--aqua);
  background: var(--aqua-a12);
  box-shadow: inset 0 0 0 1px var(--aqua-a20);
}

.tone-pink .sc-icon {
  color: var(--pink);
  background: color-mix(in srgb, var(--pink) 12%, transparent);
  box-shadow: inset 0 0 0 1px color-mix(in srgb, var(--pink) 24%, transparent);
}

.tone-warn .sc-icon {
  color: #e6a23c;
  background: rgba(230, 162, 60, 0.12);
  box-shadow: inset 0 0 0 1px rgba(230, 162, 60, 0.24);
}

.sc-body {
  min-width: 0;
}

.sc-label {
  margin: 0;
  display: flex;
  align-items: center;
  gap: 7px;
  font-size: 12.5px;
  color: var(--muted);
  letter-spacing: 0.02em;
}

.sc-mark {
  font-family: var(--mono);
  font-size: 10px;
  color: var(--pink);
  opacity: 0.8;
}

.sc-value {
  margin: 5px 0 0;
  font-family: var(--mono);
  font-size: 27px;
  font-weight: 700;
  line-height: 1.1;
  color: var(--fg-strong);
  letter-spacing: -0.01em;
}

.sc-hint {
  margin: 6px 0 0;
  font-size: 12px;
  color: var(--faint);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
</style>