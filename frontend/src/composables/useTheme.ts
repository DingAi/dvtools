import { ref } from 'vue'

export type Theme = 'dark' | 'light'

const STORAGE_KEY = 'dvtools:theme'

export const theme = ref<Theme>('dark')

export function applyTheme(next: Theme) {
  theme.value = next
  document.documentElement.dataset.theme = next
  localStorage.setItem(STORAGE_KEY, next)
}

/** Call before mounting so the first paint already uses the persisted theme. */
export function initTheme() {
  applyTheme(localStorage.getItem(STORAGE_KEY) === 'light' ? 'light' : 'dark')
}

export function toggleTheme() {
  applyTheme(theme.value === 'dark' ? 'light' : 'dark')
}
