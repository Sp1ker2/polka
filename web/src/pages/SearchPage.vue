<script setup lang="ts">
import { computed, onMounted, reactive, ref, useTemplateRef, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { books, get, stats, type Answer } from '../api'
import BookShelf from '../parts/BookShelf.vue'
import FoundPlace from '../parts/FoundPlace.vue'
import { number } from '../text'

const route = useRoute()
const router = useRouter()
const one = (v: unknown) => (typeof v === 'string' ? v : '')
const text = ref(one(route.query.q))
const author = ref(one(route.query.author))
const answer = ref<Answer | null>(null)
const failed = ref('')
const off = reactive({ notypos: false, noforms: false, noorder: false })
const field = useTemplateRef('field')
const examples = ['чудное мгновение помню я', 'все счасливые семьи похожы', 'vjhjp b cjkywt ltym xeltcysq', 'тройка птица кто тебя придумал', 'тварь дражайшая или право имею']
const authors = computed(() => [...new Set(books.value.map((b) => b.author))].sort((a, b) => a.localeCompare(b, 'ru')))
const lit = computed(() => new Set([...(answer.value?.books ?? []), ...(answer.value?.results.map((r) => r.book) ?? [])]))
const changed = computed(() => answer.value?.words.filter((w) => w.kind === 'typo' && w.as) ?? [])
const unknown = computed(() => answer.value?.words.filter((w) => w.kind === 'unknown') ?? [])

let last: AbortController | undefined
async function search(more = false) {
  last?.abort()
  const q = text.value.trim()
  if (!q) {
    answer.value = null
    failed.value = ''
    return
  }
  const mine = (last = new AbortController())
  const flags = Object.fromEntries(Object.entries(off).map(([k, v]) => [k, v ? '1' : '']))
  try {
    const next = await get<Answer>('search', { q, author: author.value, offset: more ? String(answer.value!.results.length) : '', ...flags }, mine.signal)
    if (more) next.results.unshift(...answer.value!.results)
    answer.value = next
    failed.value = ''
  } catch (e) {
    if (!mine.signal.aborted) failed.value = (e as Error).message
  }
}
let timer = 0
watch([text, author, off], () => {
  clearTimeout(timer)
  timer = window.setTimeout(() => {
    void router.replace({ query: { ...(text.value.trim() && { q: text.value.trim() }), ...(author.value && { author: author.value }) } })
    void search()
  }, 120)
})
// The "back" button brings another address of the same page.
watch(() => [one(route.query.q), one(route.query.author)] as const, ([q, a]) => {
  if (q !== text.value.trim()) text.value = q
  author.value = a
})
onMounted(() => {
  document.title = 'Полка'
  void search()
  if (matchMedia('(pointer: fine)').matches) field.value?.focus()
})
</script>

<template>
  <div class="wide">
    <h1>Помните фразу, но не помните книгу?</h1>
    <form role="search" @submit.prevent="search()">
      <input ref="field" v-model="text" type="search" maxlength="300" placeholder="Пишите как помните, можно с ошибками" aria-label="Фраза из книги" autocomplete="off" spellcheck="false" />
    </form>
    <div v-if="text" class="tools">
      <label>Автор <select v-model="author"><option value="">любой</option><option v-for="a in authors" :key="a">{{ a }}</option></select></label>
      <details>
        <summary>Как искать</summary>
        <label><input type="checkbox" :checked="!off.notypos" @change="off.notypos = !off.notypos" /> прощать опечатки</label>
        <label><input type="checkbox" :checked="!off.noforms" @change="off.noforms = !off.noforms" /> искать другие формы слов</label>
        <label><input type="checkbox" :checked="!off.noorder" @change="off.noorder = !off.noorder" /> учитывать порядок слов</label>
        <p class="soft">«В кавычках» — точно слово в слово. Минус перед словом убирает места, где оно есть.</p>
      </details>
    </div>
    <ul v-else class="examples"><li v-for="e in examples" :key="e"><button type="button" @click="text = e">{{ e }}</button></li></ul>

    <p v-if="failed" class="problem" role="alert">{{ failed }}</p>
    <section v-if="answer" aria-label="Что нашлось" class="answer">
      <p class="soft state" role="status">
        <template v-if="answer.query !== text.trim() && answer.query !== text">Раскладка исправлена: «{{ answer.query }}». </template>
        <template v-if="changed.length">Прочитано как <template v-for="(w, i) in changed" :key="i">{{ i ? ', ' : '' }}«{{ w.as }}» вместо «{{ w.text }}»</template>. </template>
        <template v-if="unknown.length">Таких слов в книгах нет: {{ unknown.map((w) => w.text).join(', ') }}. </template>
        <template v-if="stats">Просмотрено {{ number(stats.words) }} слов за {{ (answer.micros / 1000).toFixed(1).replace('.', ',') }} мс.</template>
      </p>
      <p v-if="!answer.results.length && !answer.books.length" class="nothing">Ничего похожего. Попробуйте другие слова из этой фразы, лучше редкие.</p>
      <FoundPlace v-for="r in answer.results" :key="`${r.book}/${r.chapter}/${r.paragraph}`" :found="r" />
      <button v-if="answer.more" type="button" class="button plain" @click="search(true)">Показать ещё</button>
    </section>
  </div>
  <section class="wide library" aria-label="Все книги"><BookShelf :books="books" :lit="lit" /></section>
</template>

<style scoped>
h1 { margin: 30px 0 20px; }
input[type='search'] { width: 100%; padding: 17px 22px; font-size: 20px; border: 2px solid var(--accent); border-radius: 13px; background: var(--card); }
input[type='search']::placeholder { color: var(--soft); opacity: 1; }
.tools { display: flex; flex-wrap: wrap; gap: 8px 26px; margin-top: 12px; align-items: start; font-size: 16px; }
select { min-height: 40px; padding: 4px 8px; border-radius: 7px; border: 1.5px solid var(--line); background: var(--card); max-width: 220px; }
summary { cursor: pointer; padding: 8px 0; }
.tools details label { display: block; padding: 7px 0; }
.tools input { accent-color: var(--accent); width: 17px; height: 17px; vertical-align: -3px; }
.examples { display: flex; flex-wrap: wrap; gap: 8px 10px; margin-top: 14px; }
.examples button { padding: 6px 13px; border-radius: 8px; border: 1.5px solid var(--line); background: none; font: italic 400 16.5px 'Literata Variable', serif; text-align: left; }
.examples button:hover { background: var(--card); }
.answer { display: grid; gap: 14px; margin-top: 18px; justify-items: stretch; }
.answer .button { justify-self: center; }
.state { font-size: 15px; }
.nothing { padding: 26px 0; font-size: 19px; }
.library { margin-top: 46px; }
.problem { margin-top: 16px; }
</style>
