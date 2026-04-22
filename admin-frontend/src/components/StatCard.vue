<script setup lang="ts">
defineProps<{
  value: string | number
  label: string
  icon?: string
  color?: string
  trend?: number   // percentage change, e.g. 12.3 or -5.2
  prefix?: string  // e.g. '¥'
  suffix?: string  // e.g. '%'
}>()

const trendColor = (t: number | undefined) => {
  if (!t) return 'var(--color-text-secondary)'
  return t > 0 ? 'var(--color-success)' : 'var(--color-danger)'
}

const trendIcon = (t: number | undefined) => {
  if (!t) return '→'
  return t > 0 ? '↑' : '↓'
}
</script>

<template>
  <div class="stat-card">
    <div class="stat-card__header">
      <span class="stat-card__label">{{ label }}</span>
      <div v-if="icon" class="stat-card__icon" :style="{ background: (color || 'var(--color-primary)') + '15' }">
        <el-icon :size="20" :color="color || 'var(--color-primary)'"><component :is="icon" /></el-icon>
      </div>
    </div>
    <div class="stat-card__value">
      <span v-if="prefix" class="stat-card__prefix">{{ prefix }}</span>
      {{ value }}
      <span v-if="suffix" class="stat-card__suffix">{{ suffix }}</span>
    </div>
    <div v-if="trend !== undefined" class="stat-card__trend" :style="{ color: trendColor(trend) }">
      <span>{{ trendIcon(trend) }}</span>
      <span>{{ Math.abs(trend).toFixed(1) }}%</span>
    </div>
  </div>
</template>

<style scoped>
.stat-card {
  background: var(--color-card);
  border-radius: var(--radius-md);
  border: 1px solid var(--color-border);
  padding: 20px;
  transition: box-shadow 0.2s ease, transform 0.2s ease;
  box-shadow: var(--shadow-sm);
}
.stat-card:hover {
  box-shadow: var(--shadow-md);
  transform: translateY(-2px);
}
.stat-card__header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.stat-card__label {
  color: var(--color-text-secondary);
  font-size: 13px;
  font-weight: 500;
}
.stat-card__icon {
  width: 36px;
  height: 36px;
  border-radius: var(--radius-sm);
  display: flex;
  align-items: center;
  justify-content: center;
}
.stat-card__value {
  font-size: 28px;
  font-weight: 700;
  color: var(--color-text);
  line-height: 1.2;
}
.stat-card__prefix,
.stat-card__suffix {
  font-size: 16px;
  font-weight: 500;
  color: var(--color-text-secondary);
}
.stat-card__trend {
  margin-top: 8px;
  font-size: 13px;
  font-weight: 500;
  display: flex;
  align-items: center;
  gap: 4px;
}
</style>
