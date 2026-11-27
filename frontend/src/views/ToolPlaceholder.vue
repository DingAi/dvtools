<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import type { ToolDef } from '../config/tools'

const route = useRoute()
const tool = computed(() => route.meta.tool as ToolDef | undefined)
</script>

<template>
  <section v-if="tool" class="flex min-h-full flex-col">
    <header class="flex shrink-0 items-start justify-between gap-6 bg-panel px-6 py-5">
      <div class="min-w-0">
        <h1 class="text-lg font-semibold tracking-tight">{{ tool.label }}</h1>
        <p class="mt-0.5 max-w-2xl text-sm leading-relaxed text-muted">{{ tool.description }}</p>
      </div>
      <span class="badge">开发中</span>
    </header>

    <div class="grid flex-1 place-items-center px-6 py-6">
      <div class="empty-state">
        <span class="empty-icon">
          <AppIcon :name="tool.icon" :size="22" />
        </span>
        <p class="mt-3 text-md font-semibold">面板占位</p>
        <p class="mt-1 text-sm text-muted">
          布局与工具栏已就绪，在此接入「{{ tool.label }}」的具体功能。
        </p>
        <ul class="mt-4 flex flex-wrap justify-center gap-2">
          <li v-for="feature in tool.features" :key="feature" class="chip">{{ feature }}</li>
        </ul>
      </div>
    </div>
  </section>
</template>

<style lang="less" scoped>
.badge {
  display: inline-flex;
  flex: none;
  align-items: center;
  height: 24px;
  padding: 0 11px;
  border-radius: 999px;
  background-color: var(--color-highlight);
  color: var(--color-on-highlight);
  font-size: var(--text-xs);
  line-height: var(--text-xs--line-height);
  letter-spacing: 0.02em;
}

.empty-state {
  width: 100%;
  max-width: 460px;
  padding: 32px;
  border-radius: var(--radius-lg);
  background-color: var(--color-panel);
  box-shadow: var(--shadow-raised);
  text-align: center;
}

.empty-icon {
  display: inline-grid;
  place-items: center;
  width: 54px;
  height: 54px;
  border-radius: var(--radius-lg);
  background-color: var(--color-accent);
  color: var(--color-on-accent);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.22);
}

.chip {
  padding: 4px 11px;
  border-radius: 999px;
  background-color: var(--color-raised);
  color: var(--color-muted);
  font-size: var(--text-xs);
  line-height: var(--text-xs--line-height);
}
</style>
