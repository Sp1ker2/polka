<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { books, get, type Chapter } from '../api'
import { quotation } from '../text'
import { recall, remember } from '../theme'

const route = useRoute()
const router = useRouter()
const id = route.params.id as string
const number = Number(route.params.chapter)
const book = books.value.find((b) => b.id === id)
const chapter = ref<Chapter | null>(null)
const failed = ref('')
const size = ref(Number(recall('polka-size')) || 20)
const marked = ref(route.query.p === undefined ? -1 : Number(route.query.p))
const both = route.query.with !== undefined // the phrase goes on in the next paragraph
const picked = ref<{ word: string; x: number; y: number } | null>(null)
const quoted = ref<{ text: string; paragraph: number; x: number; y: number; done: string } | null>(null)

function resize(by: number) {
  size.value = Math.min(30, Math.max(15, size.value + by))
  remember('polka-size', String(size.value))
}

let watcher: IntersectionObserver | undefined
onMounted(async () => {
  try {
    chapter.value = await get<Chapter>(`books/${id}/${number}`)
  } catch (e) {
    failed.value = (e as Error).message
    return
  }
  document.title = `${book?.title} — Полиця`
  await nextTick()
  const all = [...document.querySelectorAll<HTMLElement>('[data-p]')]
  if (marked.value >= 0) all[marked.value]?.scrollIntoView({ block: 'center' })
  // Remembers the paragraph at the top of the screen.
  watcher = new IntersectionObserver((seen) => {
    const top = seen.find((s) => s.isIntersecting)
    if (top) remember(`polka-at-${id}`, `${number}:${(top.target as HTMLElement).dataset.p}`)
  }, { rootMargin: '0px 0px -75% 0px' })
  for (const p of all) watcher.observe(p)
})
onBeforeUnmount(() => watcher?.disconnect())

/** A double click on a word offers to see where else it is. */
function pick() {
  const selection = getSelection()
  const word = selection?.toString().trim() ?? ''
  if (!/^[а-яіїєґ'’ʼ]+$/i.test(word)) return (picked.value = null)
  const box = selection!.getRangeAt(0).getBoundingClientRect()
  picked.value = { word, x: Math.min(innerWidth - 190, Math.max(8, box.left)), y: box.top + scrollY }
}
/** A selected piece of the text can be taken with its author. */
function select() {
  const selection = getSelection()
  const range = selection?.rangeCount ? selection.getRangeAt(0) : null
  const from = range && (range.startContainer as Node).parentElement?.closest<HTMLElement>('.text [data-p]')
  const text = selection?.toString().trim() ?? ''
  if (!range || !from || !text.includes(' ')) return (quoted.value = null)
  const box = range.getBoundingClientRect()
  quoted.value = { text, paragraph: Number(from.dataset.p), x: Math.min(innerWidth - 230, Math.max(8, box.left)), y: box.bottom + scrollY + 8, done: '' }
}
async function quote() {
  if (!quoted.value || !book) return
  const link = new URL(router.resolve({ path: `/read/${id}/${number}`, query: { p: quoted.value.paragraph } }).href, location.href)
  try {
    await navigator.clipboard.writeText(`${quotation(quoted.value.text, book, book.chapters.length > 1 ? chapter.value!.title : '')}\n${link}`)
    quoted.value.done = 'Скопійовано'
  } catch {
    quoted.value.done = 'Браузер не дозволив'
  }
}
onMounted(() => document.addEventListener('selectionchange', select))
onBeforeUnmount(() => document.removeEventListener('selectionchange', select))

function keys(e: KeyboardEvent) {
  if (e.target instanceof HTMLInputElement || e.altKey || e.ctrlKey || e.metaKey || !book) return
  if (e.key === 'ArrowRight' && number + 1 < book.chapters.length) void router.push(`/read/${id}/${number + 1}`)
  if (e.key === 'ArrowLeft' && number > 0) void router.push(`/read/${id}/${number - 1}`)
}
onMounted(() => addEventListener('keydown', keys))
onBeforeUnmount(() => removeEventListener('keydown', keys))
</script>

<template>
  <article class="page" :style="{ '--size': size + 'px' }">
    <div class="bar">
      <RouterLink :to="`/book/${id}`">{{ book?.title ?? 'До книги' }}</RouterLink>
      <span><button type="button" aria-label="Дрібніше" @click="resize(-1)">А</button><button type="button" aria-label="Більше" class="more" @click="resize(1)">А</button></span>
    </div>
    <p v-if="failed" class="problem" role="alert">{{ failed }}</p>
    <template v-if="chapter">
      <h1 v-if="book && book.chapters.length > 1">{{ chapter.title }}</h1><h1 v-else>{{ book?.title }}</h1>
      <div class="text" lang="uk" @dblclick="pick" @pointerdown="picked = null">
        <p v-for="(p, i) in chapter.paragraphs" :key="i" :data-p="i" :class="{ verse: p.includes('\n'), marked: i === marked || (both && i === marked + 1) }">{{ p }}</p>
      </div>
      <nav v-if="book" aria-label="Розділи">
        <RouterLink v-if="number > 0" class="button plain" :to="`/read/${id}/${number - 1}`">Назад</RouterLink><span v-else></span>
        <RouterLink v-if="number + 1 < book.chapters.length" class="button" :to="`/read/${id}/${number + 1}`">Далі: {{ book.chapters[number + 1] }}</RouterLink>
      </nav>
    </template>
    <RouterLink v-if="picked" class="button pick" :to="`/word/${picked.word}`" :style="{ left: picked.x + 'px', top: picked.y - 50 + 'px' }">Де ще є це слово</RouterLink>
    <button v-if="quoted" type="button" class="button pick" :style="{ left: quoted.x + 'px', top: quoted.y + 'px' }" @pointerdown.prevent @click="quote"><span aria-live="polite">{{ quoted.done || 'Скопіювати цитату' }}</span></button>
  </article>
</template>

<style scoped>
.page { width: min(100% - 20px, 780px); margin: 14px auto 0; background: light-dark(#fff, #16201e); border-radius: 12px; padding: 14px clamp(16px, 6vw, 64px) 44px; }
.bar { display: flex; justify-content: space-between; align-items: center; gap: 12px; padding-bottom: 12px; border-bottom: 1px solid var(--line); }
.bar button { border: 0; background: none; font: 600 15px 'Literata Variable', serif; padding: 6px 12px; }
.bar .more { font-size: 23px; }
h1 { font-size: 32px; margin: 34px 0 22px; }
.text { font: 400 var(--size)/1.62 'Literata Variable', Georgia, serif; hyphens: auto; }
.text p { margin-bottom: .55em; text-indent: 1.5em; }
.text .verse { white-space: pre-line; text-indent: 0; margin-bottom: 1.2em; hyphens: none; }
.marked { background: var(--mark); border-radius: 5px; box-shadow: 0 0 0 6px var(--mark); animation: fade 5s 2s forwards; }
@keyframes fade { to { background: transparent; box-shadow: none; } }
nav { display: flex; justify-content: space-between; gap: 12px; margin-top: 38px; }
.pick { position: absolute; z-index: 2; font-size: 15px; padding: 8px 12px; }
</style>
