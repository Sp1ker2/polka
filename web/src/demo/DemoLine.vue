<script setup lang="ts">
import { computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import { state } from './library'
import { demo } from './start'

const route = useRoute()
// The shelf and the books open without the index. It is brought where it is
// needed, but if the reader saves traffic, only after the first question.
const saves = (navigator as { connection?: { saveData?: boolean } }).connection?.saveData
watch(() => [route.path, state.stage] as const, ([path, stage]) => {
  if (!saves && stage === 'shelf' && route.matched.length && (path === '/' || path.startsWith('/word/'))) void demo.prepare()
}, { immediate: true })

const part = computed(() => (state.total ? Math.min(1, state.loaded / state.total) : 0))
const says = computed(() => {
  const [name, end] = state.stage === 'start' ? ['Загружаем библиотеку', 'Открываем'] : ['Загружаем поиск', 'Готовим поиск']
  if (part.value === 1) return `${end}…`
  return part.value ? `${name}: ${Math.round(part.value * 100)}% из ${(state.total / 1e6).toFixed(1).replace('.', ',')} МБ` : `${name}…`
})
</script>

<template>
  <div class="wide soft demo">
    <p v-if="state.stage === 'failed'" role="alert">Поиск не загрузился. <button type="button" @click="demo.retry">Повторить</button></p>
    <p v-else-if="state.stage === 'start' || state.stage === 'index'" class="load">{{ says }}<progress :value="part" aria-label="Загрузка"></progress></p>
    <p v-else>Работает в вашем браузере, без сервера</p>
    <a href="https://sp1ker2.github.io/" target="_top">Все проекты</a>
  </div>
</template>

<style scoped>
.demo { display: flex; align-items: baseline; gap: 4px 20px; padding-block: 8px 6px; font-size: 14px; }
@media (max-width: 420px) { .demo { font-size: 13px; column-gap: 12px; } }
@media (max-width: 370px) { .demo { justify-content: space-between; min-height: 53px; } } /* two lines, nothing jumps */
a { color: inherit; flex: none; }
.load { position: relative; font-variant-numeric: tabular-nums; }
progress { position: absolute; left: 0; bottom: -4px; width: 100%; height: 3px; appearance: none; border: 0; border-radius: 2px; overflow: hidden; background: var(--line); }
progress::-webkit-progress-bar { background: var(--line); }
progress::-webkit-progress-value { background: var(--accent); }
progress::-moz-progress-bar { background: var(--accent); }
button { padding: 0; border: 0; background: none; color: var(--accent); text-decoration: underline; text-underline-offset: 3px; }
</style>
