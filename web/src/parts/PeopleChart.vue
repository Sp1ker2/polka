<script setup lang="ts">
import { computed, ref } from 'vue'
import { plural } from '../text'

const props = defineProps<{ people: { name: string; chapters: number[] }[]; chapters: string[]; book: string }>()
const most = computed(() => Math.max(...props.people.flatMap((p) => p.chapters)))
const shown = ref<[number, number] | null>(null)
// One colour: more names, more colour. The root makes single mentions visible.
const strength = (n: number) => (n ? 18 + 82 * Math.sqrt(n / most.value) : 0)
const total = (p: number[]) => p.reduce((a, b) => a + b, 0)
</script>

<template>
  <div class="chart" role="img" :aria-label="`Як часто імена трапляються в розділах: ${people.map((p) => `${p.name} ${total(p.chapters)}`).join(', ')}`" @pointerleave="shown = null">
    <div v-for="(p, y) in people" :key="p.name" class="row">
      <span>{{ p.name }}</span>
      <div class="cells" :class="{ many: chapters.length > 90 }"><RouterLink v-for="(n, x) in p.chapters" :key="x" tabindex="-1" :to="`/read/${book}/${x}`" :aria-label="chapters[x]" :style="{ '--n': strength(n) + '%' }" @pointerenter="shown = [y, x]"></RouterLink></div>
    </div>
  </div>
  <p class="soft note"><template v-if="shown">{{ chapters[shown[1]] }}: {{ people[shown[0]]!.name }}, {{ people[shown[0]]!.chapters[shown[1]] }} {{ plural(people[shown[0]]!.chapters[shown[1]]!, 'раз', 'рази', 'разів') }}</template><template v-else>Стовпчик — розділ: що густіший колір, то частіше в ньому звучить ім’я.</template></p>
</template>

<style scoped>
.chart { background: var(--card); border-radius: 12px; padding: 16px; display: grid; }
.row { display: grid; grid-template-columns: 130px 1fr; align-items: center; gap: 12px; }
.row > span { text-align: right; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; font-size: 15px; }
.cells { display: flex; gap: 2px; min-width: 0; }
.cells.many { gap: 0; }
.cells a { flex: 1 1 0; min-width: 0; height: 24px; border-block: 1px solid var(--card); background: linear-gradient(color-mix(in oklab, var(--bar) var(--n), var(--wall)) 0 0) content-box; }
.cells a:hover { outline: 2px solid var(--ink); z-index: 1; }
.note { margin-top: 8px; font-size: 15px; min-height: 1.5em; }
@media (max-width: 600px) { .row { grid-template-columns: 84px 1fr; gap: 8px; } .chart { padding: 10px; } .row > span { font-size: 13px; } }
</style>
