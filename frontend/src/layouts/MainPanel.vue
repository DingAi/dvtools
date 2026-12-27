<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { CheckIcon, ChevronDownIcon, CommandLineIcon } from '@heroicons/vue/24/outline'
import { TOOL_GROUPS, type ToolGroup } from '../config/tools'
import { GetOSInfo } from '../../bindings/dvtools/service/systemservice.js';


const route = useRoute()

const activeGroup = computed(() =>
  TOOL_GROUPS.find((group) => group.items.some((item) => item.id === route.name)),
)
const activeItem = computed(() =>
  activeGroup.value?.items.find((item) => item.id === route.name),
)

const openGroupId = ref<string | null>(null)

function toggleGroup(group: ToolGroup) {
  openGroupId.value = openGroupId.value === group.id ? null : group.id
}

function isGroupActive(group: ToolGroup) {
  return group.items.some((item) => item.id === route.name)
}
const osInfo = ref<Record<string, string | undefined> | null>(null)

const closeMenus = () => (openGroupId.value = null)

// Navigating (even to the current page) should always dismiss the dropdown.
watch(() => route.fullPath, closeMenus)

const onKeydown = (event: KeyboardEvent) => {
  if (event.key === 'Escape') closeMenus()
}

onMounted(() => {
  document.addEventListener('click', closeMenus)
  document.addEventListener('keydown', onKeydown)
})

onUnmounted(() => {
  document.removeEventListener('click', closeMenus)
  document.removeEventListener('keydown', onKeydown)
})

const clock = ref('')
let clockTimer: number | undefined

const systemInfo = ref<string | null>(null)

function tick() {
  clock.value = new Date().toLocaleTimeString('zh-CN', { hour12: false })
}

const getOSInfo = async () => {
  try {
    osInfo.value = await GetOSInfo()
    const info = osInfo.value
    systemInfo.value = [info?.os, info?.arch, info?.hostname].filter(Boolean).join(' ')
  } catch (err) {
    console.error('Failed to get OS info:', err)
    systemInfo.value = 'Unknown OS'
  }
}

onMounted(() => {
  tick()
  clockTimer = window.setInterval(tick, 1000)
  void getOSInfo()
})

onUnmounted(() => {
  window.clearInterval(clockTimer)
})
</script>

<template>
  <div class="flex h-screen flex-col overflow-hidden bg-mk-bg">
    <header
      class="flex h-14 shrink-0 items-center gap-4 border-b border-mk-comment bg-mk-surface px-4"
    >
      <div class="flex shrink-0 items-center gap-2.5">
        <span class="grid h-8 w-8 place-items-center rounded-lg bg-mk-green text-mk-bg">
          <CommandLineIcon class="h-5 w-5" />
        </span>
        <span class="hidden text-lg font-bold tracking-tight text-mk-foreground sm:inline">
          DingVi's Tools
        </span>
      </div>

      <span class="h-6 w-px shrink-0 bg-mk-comment/60"></span>

      <nav class="no-scrollbar flex min-w-0 flex-1 items-center gap-1 overflow-x-auto" aria-label="工具">
        <template v-for="group in TOOL_GROUPS" :key="group.id">
          <!-- Single-page group: direct link -->
          <RouterLink
            v-if="group.items.length === 1"
            :to="`/${group.items[0].path}`"
            class="nav-item"
            :class="{ 'nav-item-active': isGroupActive(group) }"
          >
            <component :is="group.icon" class="h-4 w-4 shrink-0" />
            <span>{{ group.label }}</span>
          </RouterLink>

          <!-- Multi-page group: dropdown -->
          <div v-else class="relative" @click.stop>
            <button
              type="button"
              class="nav-item"
              :class="{ 'nav-item-open': isGroupActive(group) }"
              :aria-expanded="openGroupId === group.id"
              aria-haspopup="menu"
              @click="toggleGroup(group)"
            >
              <component :is="group.icon" class="h-4 w-4 shrink-0" />
              <span>{{ group.label }}</span>
              <ChevronDownIcon
                class="h-3.5 w-3.5 shrink-0 opacity-70 transition-transform"
                :class="{ 'rotate-180': openGroupId === group.id }"
              />
            </button>

            <div
              v-if="openGroupId === group.id"
              class="menu-panel"
              role="menu"
              :aria-label="group.label"
            >
              <RouterLink
                v-for="item in group.items"
                :key="item.id"
                :to="`/${item.path}`"
                class="menu-item"
                :class="{ 'menu-item-active': route.name === item.id }"
                role="menuitem"
                @click="closeMenus"
              >
                <span>{{ item.label }}</span>
                <CheckIcon v-if="route.name === item.id" class="h-3.5 w-3.5 shrink-0" />
              </RouterLink>
            </div>
          </div>
        </template>
      </nav>

      <div class="hidden shrink-0 items-center gap-2 text-xs text-mk-comment lg:flex">
        <span class="rounded border border-mk-comment/60 px-1.5 py-0.5 font-mono">Wails v3</span>
      </div>
    </header>

    <main class="min-h-0 flex-1 overflow-auto custom-scrollbar">
      <RouterView v-slot="{ Component }">
        <Transition name="page" mode="out-in">
          <component :is="Component" />
        </Transition>
      </RouterView>
    </main>

    <footer
      class="flex h-7 shrink-0 items-center justify-between gap-4 border-t border-mk-comment bg-mk-surface px-4 text-xs"
    >
      <div class="flex min-w-0 items-center gap-2">
        <span class="rounded-sm bg-purple-600 px-1 text-white"> {{ osInfo?.os ?? 'unknown' }}</span>
        <span class="flex items-center gap-1.5 text-mk-green">
          <span class="status-dot"></span>
          就绪
        </span>
        <template v-if="activeItem">
          <span class="h-3 w-px bg-mk-comment/60"></span>
          <span class="truncate text-mk-foreground">{{ activeGroup?.label }}</span>
          <span v-if="activeGroup && activeGroup.items.length > 1" class="text-mk-comment">›</span>
          <span v-if="activeGroup && activeGroup.items.length > 1" class="truncate text-mk-cyan">
            {{ activeItem.label }}
          </span>
        </template>
      </div>
      <div class="flex shrink-0 items-center gap-3">
        <span class="text-mk-comment">UTF-8</span>
        <span class="text-mk-comment">v0.1.0</span>
        <span class="font-mono text-mk-yellow">{{ clock }}</span>
      </div>
    </footer>
  </div>
</template>

<style lang="less" scoped>
.nav-item {
  display: inline-flex;
  flex-shrink: 0;
  align-items: center;
  gap: 0.5rem;
  height: 2.25rem;
  padding: 0 0.75rem;
  border: 1px solid transparent;
  border-radius: 0.5rem;
  color: color-mix(in srgb, var(--color-mk-foreground) 85%, transparent);
  font-size: 0.875rem;
  white-space: nowrap;
  cursor: pointer;
  transition:
    background-color 0.15s ease,
    color 0.15s ease,
    border-color 0.15s ease;

  &:hover {
    background-color: var(--color-mk-input-hover);
    color: var(--color-mk-foreground);
  }
}

/* Direct link on the current page. */
.nav-item-active {
  background-color: var(--color-mk-green);
  color: var(--color-mk-bg);
  font-weight: 700;

  &:hover {
    background-color: var(--color-mk-green-hover);
    color: var(--color-mk-bg);
  }
}

/* Group that contains the current page. */
.nav-item-open {
  border-color: color-mix(in srgb, var(--color-mk-green) 35%, transparent);
  background-color: color-mix(in srgb, var(--color-mk-green) 12%, transparent);
  color: var(--color-mk-green);
}

.menu-panel {
  position: absolute;
  top: calc(100% + 6px);
  left: 0;
  z-index: 50;
  min-width: 11rem;
  padding: 0.375rem;
  border: 1px solid var(--color-mk-comment);
  border-radius: 0.75rem;
  background-color: var(--color-mk-surface);
  box-shadow: 0 12px 28px rgb(0 0 0 / 0.45);
}

.menu-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  padding: 0.5rem 0.75rem;
  border-radius: 0.5rem;
  color: var(--color-mk-foreground);
  font-size: 0.875rem;
  transition:
    background-color 0.15s ease,
    color 0.15s ease;

  &:hover {
    background-color: var(--color-mk-input-hover);
  }
}

.menu-item-active {
  background-color: color-mix(in srgb, var(--color-mk-green) 14%, transparent);
  color: var(--color-mk-green);
}

.status-dot {
  width: 0.375rem;
  height: 0.375rem;
  border-radius: 999px;
  background-color: var(--color-mk-green);
}

.page-enter-active,
.page-leave-active {
  transition: opacity 0.12s ease;
}

.page-enter-from,
.page-leave-to {
  opacity: 0;
}
</style>
