<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import AppIcon from '../components/AppIcon.vue'
import { TOOLS } from '../config/tools'
import { theme, toggleTheme } from '../composables/useTheme'
import { GetOSInfo } from '../../bindings/dvtools/service/systemservice.js';

const route = useRoute()
const activeTool = computed(() => TOOLS.find((tool) => tool.id === route.name))

const clock = ref('')
let clockTimer: number | undefined

const systemInfo = ref<string | null>(null)

function tick() {
  clock.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
}

const getOSInfo = async () => {
  const osInfo = await GetOSInfo();
  console.log(osInfo);
  if (!osInfo) {
    return 'Unknown OS';
  }
  return `${osInfo.arch} ${osInfo.hostname} ${osInfo.os}`;
};


onMounted(() => {
  tick()
  clockTimer = window.setInterval(tick, 1000)
  getOSInfo().then(info => {
    systemInfo.value = info;
  }).catch(err => {
    console.error('Failed to get OS info:', err);
    systemInfo.value = 'Unknown OS';
  });
})

onUnmounted(() => {
  window.clearInterval(clockTimer)
})
</script>

<template>
  <div class="flex h-screen flex-col overflow-hidden bg-canvas text-ink">
    <!-- Toolbar -->
    <header class="flex h-14 shrink-0 items-center gap-3 bg-surface px-3">
      <div class="flex items-center gap-2.5">
        <span class="brand-mark">
          <AppIcon name="terminal" :size="17" />
        </span>
        <div class="flex flex-col">
          <span class="text-md font-semibold leading-none tracking-tight">DVTools</span>
          <!-- <span class="mt-1 text-[11px] leading-none text-dim">开发者工具箱</span> -->
        </div>
      </div>

      <nav class="flex min-w-0 items-center gap-1.5 pl-2" aria-label="工具">
        <RouterLink
          v-for="tool in TOOLS"
          :key="tool.id"
          :to="{ name: tool.id }"
          class="tool-tab"
        >
          <AppIcon :name="tool.icon" :size="15" />
          <span>{{ tool.label }}</span>
        </RouterLink>
      </nav>

      <div class="ml-auto flex items-center gap-1">
        <button
          type="button"
          class="icon-btn"
          :title="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'"
          :aria-label="theme === 'dark' ? '切换到浅色主题' : '切换到深色主题'"
          @click="toggleTheme"
        >
          <AppIcon :name="theme === 'dark' ? 'sun' : 'moon'" :size="15" />
        </button>
      </div>
    </header>

    <!-- Workspace -->
    <main class="min-h-0 flex-1 overflow-auto">
      <RouterView />
    </main>

    <!-- Status bar -->
    <footer
      class="flex h-7 shrink-0 bg-surface px-3 text-[11px]"
    > 
      <div class="flex ">
        <span class="text-muted">{{ systemInfo }}</span>
      </div>
      <div class="flex items-center gap-2.5">
        <span class="status-live">
          <span class="status-dot"></span>
          就绪
        </span>
        <span class="text-muted">{{ activeTool?.label ?? '未选择工具' }}</span>
      </div>
      <div class="flex items-center gap-2.5">
        <span class="status-chip">UTF-8</span>
        <span class="version-chip">v0.1.0</span>
        <span class="tabular-nums text-muted">{{ clock }}</span>
      </div>
    </footer>
  </div>
</template>

<style lang="less" scoped>
.brand-mark {
  display: grid;
  place-items: center;
  width: 30px;
  height: 30px;
  border-radius: var(--radius-md);
  background-color: var(--color-accent);
  color: var(--color-on-accent);
  box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.22);
}

.tool-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 12px;
  border-radius: var(--radius-md);
  background-color: transparent;
  color: var(--color-muted);
  font-size: var(--text-sm);
  line-height: var(--text-sm--line-height);
  white-space: nowrap;
  transition:
    background-color 0.12s ease,
    color 0.12s ease;

  svg {
    opacity: 0.9;
  }

  &:hover {
    background-color: var(--color-raised);
    color: var(--color-ink);
  }

  &.router-link-active {
    background-color: var(--color-accent);
    color: var(--color-on-accent);
    box-shadow: inset 0 1px 0 rgb(255 255 255 / 0.2);

    svg {
      opacity: 1;
    }

    &:hover {
      background-color: var(--color-accent-hover);
      color: var(--color-on-accent);
    }
  }
}

.icon-btn {
  display: grid;
  place-items: center;
  width: 32px;
  height: 32px;
  border: 0;
  border-radius: var(--radius-md);
  background-color: var(--color-raised);
  color: var(--color-muted);
  cursor: pointer;
  transition:
    background-color 0.12s ease,
    color 0.12s ease;

  &:hover {
    background-color: var(--color-hover);
    color: var(--color-ink);
  }

  &:active {
    background-color: var(--color-accent-soft);
    color: var(--color-accent-ink);
  }
}

.status-live {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--color-ok);
}

.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 999px;
  background-color: var(--color-ok);
  box-shadow: 0 0 0 3px rgb(47 208 138 / 0.16);
}

.status-chip {
  display: inline-flex;
  align-items: center;
  height: 18px;
  padding: 0 7px;
  border-radius: 999px;
  background-color: var(--color-raised);
  color: var(--color-muted);
  letter-spacing: 0.02em;
}

.version-chip {
  display: inline-flex;
  align-items: center;
  height: 18px;
  padding: 0 7px;
  border-radius: 999px;
  background-color: var(--color-highlight);
  color: var(--color-on-highlight);
  font-variant-numeric: tabular-nums;
  letter-spacing: 0.02em;
}
</style>
