<script setup lang="ts">
import { computed } from 'vue'
import type { Book } from '../api'
import { cloths, spine } from '../text'
import { dark } from '../theme'

const props = defineProps<{ books: Book[]; lit?: Set<number>; chosen?: string }>()
// Authors stand together, one colour for an author.
const authors = computed(() => [...new Set(props.books.map((b) => b.author))].sort((a, b) => a.localeCompare(b, 'uk')))
const sorted = computed(() =>
  props.books
    .map((book, index) => ({ book, index, color: cloths[authors.value.indexOf(book.author) % cloths.length]!, ...spine(book) }))
    .sort((a, b) => a.book.author.localeCompare(b.book.author, 'uk') || a.book.year - b.book.year),
)
</script>

<template>
  <ul class="shelf" :class="{ search: lit?.size }">
    <li v-for="(s, n) in sorted" :key="s.book.id" :class="{ lit: lit?.has(s.index) }" :style="{ '--n': n }">
      <RouterLink
        :to="`/book/${s.book.id}`" :class="`b${s.bands}`" :title="`${s.book.author}. ${s.book.title}`"
        :style="{ width: s.width + 'px', height: s.height + 'px', background: s.color, viewTransitionName: `book-${s.book.id}` }"
      ><span class="t" :style="{ fontSize: `${s.font || 9}px` }">{{ s.book.title }}</span><span v-if="s.surname" class="a">{{ s.surname }}</span></RouterLink>
    </li>
    <li class="owl" :class="{ day: !dark }" aria-hidden="true">
      <svg viewBox="0 0 70 86" width="70" height="86">
        <ellipse cx="35" cy="50" rx="27" ry="33" fill="#7b5a3a" /><path d="M12 24 L10 6 L28 17Z M58 24 L60 6 L42 17Z" fill="#7b5a3a" /><ellipse cx="35" cy="58" rx="17" ry="22" fill="#e8d3ae" />
        <path d="M25 52q4 4 8 0m4 0q4 4 8 0m-16 9q4 4 8 0m-4 9q4 4 8 0" stroke="#a98455" stroke-width="2" fill="none" />
        <circle cx="24" cy="32" r="11" fill="#fff" /><circle cx="46" cy="32" r="11" fill="#fff" /><g class="eyes"><circle cx="25" cy="33" r="5.500" fill="#1b1410" /><circle cx="45" cy="33" r="5.500" fill="#1b1410" /></g>
        <g class="lids" fill="#94704b"><circle cx="24" cy="32" r="11.500" /><circle cx="46" cy="32" r="11.500" /><path d="M15 34q9 6 18 0m4 0q9 6 18 0" stroke="#5a3f26" stroke-width="2" fill="none" /></g>
        <path d="M35 37l-5 5 5 7 5-7z" fill="#f0a22e" /><path d="M8 44q-5 20 8 32M62 44q5 20-8 32" stroke="#5f4329" stroke-width="7" stroke-linecap="round" fill="none" /><path d="M24 82v4m5-4v4m12-4v4m5-4v4" stroke="#f0a22e" stroke-width="3" />
      </svg>
    </li>
  </ul>
</template>

<style scoped>
.shelf {
  --row: 206px;
  display: flex; flex-wrap: wrap; gap: 0 3px; padding: 0 18px;
  background: repeating-linear-gradient(to bottom, light-dark(#c9ddd4, #0c1b18) 0 14px, transparent 28px calc(var(--row) - 16px), var(--wood) calc(var(--row) - 16px) calc(var(--row) - 5px), var(--wood-dark) calc(var(--row) - 5px) var(--row));
  border-inline: 12px solid var(--wood); border-top: 12px solid var(--wood); border-radius: 6px 6px 0 0;
}
li { height: var(--row); padding-bottom: 16px; display: flex; align-items: end; transition: translate .25s, filter .25s; }
a {
  position: relative; display: flex; align-items: center; justify-content: space-between; gap: 6px; writing-mode: vertical-rl; text-orientation: sideways; rotate: 180deg; padding: 12px 0; overflow: hidden;
  color: #fff; text-decoration: none; border-radius: 0 0 4px 4px; line-height: 1.08; transition: translate .18s;
  box-shadow: inset 5px 0 6px -4px #fff6, inset -5px 0 8px -3px #0007;
}
a:hover, a:focus-visible { translate: 0 -10px; }
.t { flex: 1; min-height: 0; max-width: 100%; font: 600 15px/1.08 'Literata Variable', serif; overflow: hidden; text-align: center; display: flex; align-items: center; justify-content: center; }
.a { font-size: 12px; }
a::before { content: ''; position: absolute; left: 0; right: 0; bottom: 5px; height: 3px; background: #ffd98acc; }
.b1::before { box-shadow: 0 -6px 0 -1px #ffd98acc; }
.b2::before { height: 6px; background: #fff5; }
.b3::before { bottom: 4px; height: 1.5px; box-shadow: 0 -4px 0 #ffd98acc; }
/* Not found: without colour, but the title can still be read. */
.search li:not(.lit):not(.owl) { filter: grayscale(1) brightness(.78); }
.search .lit { translate: 0 -14px; }
/* The books are put on the shelf one after another; the last one makes the owl jump. */
@media (prefers-reduced-motion: no-preference) {
  li:not(.owl) { animation: put .5s cubic-bezier(.3, 1.3, .5, 1) calc(var(--n) * 14ms) backwards; }
  .owl { animation: jump .5s 1s; }
}
@keyframes put { from { opacity: 0; transform: translateY(-70px) rotate(5deg); } }
@keyframes jump { 40% { transform: translateY(-16px) scale(1.04, .97); } }
.owl { margin-left: 14px; }
.eyes { animation: look 7s infinite; }
@keyframes look { 0%, 40%, 100% { translate: 0; } 45%, 65% { translate: -3px 1px; } 70%, 90% { translate: 3px -1px; } }
.lids { animation: blink 5s infinite; opacity: 0; }
.day .lids { opacity: 1; animation: none; }
@keyframes blink { 0%, 94%, 100% { opacity: 0; } 96%, 98% { opacity: 1; } }
@media (max-width: 600px) { .shelf { padding: 0 8px; border-inline-width: 8px; } }
</style>
