<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { books, get } from '../api'
import { recall, remember } from '../theme'

interface Quote { book: number; chapter: number; paragraph: number; text: string }
const quote = ref<Quote | null>(null)
const options = ref<number[]>([])
const chosen = ref<number | null>(null)
const row = ref(0)
const best = ref(Number(recall('polka-best')) || 0)
const failed = ref('')
const right = computed(() => chosen.value === quote.value?.book)

async function next() {
  try {
    const q = await get<Quote>('quote')
    const others = books.value.map((_, i) => i).filter((i) => i !== q.book)
    const picked = [q.book]
    while (picked.length < 4) picked.push(...others.splice(Math.floor(Math.random() * others.length), 1))
    options.value = picked.sort(() => Math.random() - 0.5)
    quote.value = q
    chosen.value = null
    failed.value = ''
  } catch (e) {
    failed.value = (e as Error).message
  }
}
function choose(i: number) {
  chosen.value = i
  row.value = right.value ? row.value + 1 : 0
  if (row.value > best.value) remember('polka-best', String((best.value = row.value)))
}
onMounted(() => {
  document.title = 'Вгадай книгу — Полиця'
  void next()
})
</script>

<template>
  <div class="wide guess">
    <h1>Вгадай книгу</h1>
    <p class="soft">Вгадано поспіль: {{ row }}. Найкраща серія: {{ best }}</p>
    <p v-if="failed" class="problem" role="alert">{{ failed }} <button type="button" class="button plain" @click="next">Повторити</button></p>
    <template v-if="quote">
      <blockquote>{{ quote.text }}</blockquote>
      <ul><li v-for="i in options" :key="i"><button type="button" :disabled="chosen !== null" :class="{ right: chosen !== null && i === quote.book, wrong: chosen === i && !right }" @click="choose(i)"><b>{{ books[i]!.title }}</b><span>{{ books[i]!.author }}</span></button></li></ul>
      <p v-if="chosen !== null" class="end" role="status">
        <b>{{ right ? 'Правильно!' : `Це «${books[quote.book]!.title}».` }}</b>
        <button type="button" class="button" @click="next">Наступна цитата</button>
        <RouterLink :to="{ path: `/read/${books[quote.book]!.id}/${quote.chapter}`, query: { p: quote.paragraph } }">Відкрити це місце</RouterLink>
      </p>
    </template>
  </div>
</template>

<style scoped>
.guess { max-width: 780px; }
h1 { margin: 26px 0 6px; }
blockquote { margin: 24px 0; background: var(--card); border-radius: 12px; padding: 26px 30px; font: 400 20px/1.55 'Literata Variable', serif; white-space: pre-line; }
ul { display: grid; grid-template-columns: repeat(auto-fit, minmax(260px, 1fr)); gap: 12px; }
li button { width: 100%; height: 100%; text-align: left; padding: 13px 18px; border-radius: 10px; border: 2px solid var(--line); background: none; display: grid; }
li button:not(:disabled):hover { border-color: var(--accent); background: var(--card); }
.right { border-color: var(--accent); background: var(--accent); color: var(--on-accent); }
.wrong { border-color: light-dark(#b3371c, #ff9478); text-decoration: line-through; }
.end { display: flex; flex-wrap: wrap; align-items: center; gap: 12px 20px; margin-top: 22px; }
</style>
