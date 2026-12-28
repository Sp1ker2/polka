import { ref } from 'vue'

const system = matchMedia('(prefers-color-scheme: dark)')
const now = () => (document.documentElement.dataset.theme ?? (system.matches ? 'dark' : 'light')) === 'dark'
export const dark = ref(now())
system.addEventListener('change', () => (dark.value = now()))
export function toggleTheme() {
  const next = dark.value ? 'light' : 'dark'
  document.documentElement.dataset.theme = next
  remember('polka-theme', next)
  dark.value = now()
}
export function remember(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // Storage is blocked: remembered until the page is closed.
  }
}
export function recall(key: string): string {
  try {
    return localStorage.getItem(key) ?? ''
  } catch {
    return ''
  }
}
