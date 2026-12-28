<script setup lang="ts">
import { computed } from 'vue'
import { books, type Found } from '../api'

const props = defineProps<{ found: Found }>()
const book = computed(() => books.value[props.found.book]!)
const how = { exact: 'точно', form: 'другая форма', typo: 'похоже', prefix: 'начало слова', none: 'нет' }
const place = computed(() => ({ path: `/read/${book.value.id}/${props.found.chapter}`, query: { p: props.found.paragraph, ...(props.found.across && { with: 1 }) } }))
const most = computed(() => Math.max(...props.found.reasons.map((r) => r.value)))
</script>

<template>
  <article>
    <blockquote><template v-for="(p, i) in found.parts" :key="i"><mark v-if="p.hit">{{ p.t }}</mark><template v-else>{{ p.t }}</template></template></blockquote>
    <p class="from"><RouterLink :to="place"><b>{{ book.title }}</b></RouterLink> <span class="soft">{{ book.author }}<template v-if="book.chapters.length > 1">. {{ book.chapters[found.chapter] }}</template><template v-if="found.across">. На стыке двух абзацев</template></span></p>
    <details>
      <summary>Почему нашлось: совпадение {{ Math.round(found.score * 100) }}%</summary>
      <table>
        <thead><tr><th>Вы написали</th><th>В книге</th><th>Важность слова</th></tr></thead>
        <tbody>
          <tr v-for="(r, i) in found.reasons" :key="i" :class="r.kind">
            <td>{{ r.word }}</td><td><RouterLink v-if="r.found" :to="`/word/${r.found}`">{{ r.found }}</RouterLink> <span class="soft">{{ how[r.kind] }}</span></td>
            <td><i :style="{ width: (r.value / most) * 90 + 'px' }"></i>{{ Math.round(r.value * 100) }}%</td>
          </tr>
        </tbody>
      </table>
    </details>
  </article>
</template>

<style scoped>
article { background: var(--card); border-radius: 12px; padding: 20px 24px 16px; }
blockquote { margin: 0 0 12px; font: 400 18.5px/1.55 'Literata Variable', serif; white-space: pre-line; overflow-wrap: anywhere; }
@media (prefers-reduced-motion: no-preference) {
  article { animation: found .45s cubic-bezier(.2, .9, .3, 1) backwards; }
  article:nth-of-type(2) { animation-delay: .06s; } article:nth-of-type(3) { animation-delay: .12s; } article:nth-of-type(n + 4) { animation-delay: .18s; }
  mark { animation: marker .6s .3s ease-out backwards; }
}
@keyframes found { from { opacity: 0; transform: translateY(18px); } }
@keyframes marker { from { background-size: 0 100%; } to { background-size: 100% 100%; } }
details { margin-top: 8px; font-size: 15px; }
summary { cursor: pointer; color: var(--soft); width: fit-content; }
table { margin-top: 8px; border-collapse: collapse; }
th { font-weight: 500; color: var(--soft); text-align: left; }
th, td { padding: 4px 22px 4px 0; vertical-align: baseline; }
td:last-child { font-variant-numeric: tabular-nums; white-space: nowrap; }
i { display: inline-block; height: 9px; min-width: 2px; background: var(--bar); border-radius: 0 4px 4px 0; margin-right: 8px; }
.none i { opacity: .35; }
</style>
