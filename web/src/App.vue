<script setup lang="ts">
import type { Component as AnyComponent } from 'vue'
import { useRoute } from 'vue-router'
import { books, loadBooks, problem, stats } from './api'
import { number, plural } from './text'
import { dark, toggleTheme } from './theme'

defineProps<{ line?: AnyComponent }>()
const here = useRoute()
const docs = `${import.meta.env.BASE_URL}docs/`
void loadBooks()
</script>

<template>
  <component :is="line" v-if="line" />
  <header class="wide">
    <RouterLink to="/" class="name">Полиця</RouterLink>
    <nav><RouterLink to="/guess">Вгадай книгу</RouterLink></nav>
    <button type="button" class="lamp" :class="{ on: dark }" :aria-label="dark ? 'Увімкнути день' : 'Увімкнути ніч'" :title="dark ? 'День' : 'Ніч'" @click="toggleTheme">
      <svg viewBox="0 0 60 64" width="52" height="56" aria-hidden="true">
        <path class="glow" d="M14 30 L-6 64 L66 64 L46 30Z" /><path d="M30 0V12" stroke="currentColor" stroke-width="2.5" />
        <path class="shade" d="M20 12h20l9 18H11z" /><circle class="bulb" cx="30" cy="32" r="5" />
      </svg>
    </button>
  </header>
  <main>
    <p v-if="problem" class="wide problem" role="alert">{{ problem }} <button type="button" class="button plain" @click="loadBooks">Повторити</button></p>
    <RouterView v-else-if="books.length || here.path === '/'" v-slot="{ Component, route }"><component :is="Component" :key="route.path" /></RouterView>
    <p v-else class="wide soft">Розставляємо книги…</p>
  </main>
  <footer class="wide soft">
    <p>Тексти: <a href="https://uk.wikisource.org">Вікіджерела</a><template v-if="stats">, {{ number(stats.books) }} {{ plural(stats.books, 'твір', 'твори', 'творів') }} і {{ number(stats.words) }} {{ plural(stats.words, 'слово', 'слова', 'слів') }}</template>.</p>
    <p><a :href="docs">API</a> <a href="https://github.com/Sp1ker2/polka">Як це зроблено</a></p>
  </footer>
</template>

<style scoped>
header { display: flex; align-items: center; gap: 26px; height: 68px; }
.name { font: 750 27px/1 'Literata Variable', serif; color: var(--ink); text-decoration: none; }
nav { flex: 1; }
nav a { color: var(--ink); font-weight: 500; }
.lamp { align-self: start; padding: 0; border: 0; background: none; color: var(--soft); overflow: visible; }
.lamp svg { overflow: visible; transform-origin: 50% 0; }
.lamp:hover svg { animation: swing 1.2s ease-in-out; }
.shade { fill: #d9552f; }
.bulb { fill: light-dark(#f4f0e0, #ffe9a6); }
.glow { fill: #ffe9a6; opacity: 0; transition: opacity .3s; }
.on .glow { opacity: .16; }
@keyframes swing { 25% { rotate: 7deg; } 60% { rotate: -5deg; } }
main { min-height: calc(100dvh - 160px); }
footer { display: flex; flex-wrap: wrap; justify-content: space-between; gap: 8px 24px; padding-block: 44px 28px; font-size: 15px; }
footer a { color: inherit; }
footer a + a { margin-left: 18px; }
</style>
