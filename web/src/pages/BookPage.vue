<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { books, get, type Facts } from '../api'
import { cloths, plural, readingTime, spine } from '../text'
import { recall } from '../theme'
import PeopleChart from '../parts/PeopleChart.vue'
import LostPage from './LostPage.vue'

const id = useRoute().params.id as string
const index = books.value.findIndex((b) => b.id === id)
const book = books.value[index]
const facts = ref<Facts | null>(null)
const similar = computed(() => (facts.value?.similar ?? []).flatMap((s) => books.value.find((b) => b.id === s) ?? []))
const authors = [...new Set(books.value.map((b) => b.author))].sort((a, b) => a.localeCompare(b, 'uk'))
const cloth = (author: string) => cloths[authors.indexOf(author) % cloths.length]
// Where the reader has stopped: "chapter:paragraph".
const [chapter, paragraph] = recall(`polka-at-${id}`).split(':')
const goOn = chapter ? { path: `/read/${id}/${chapter}`, query: { p: paragraph } } : null
onMounted(async () => {
  if (!book) return
  document.title = `${book.title} — Полиця`
  facts.value = await get<Facts>(`books/${id}/facts`).catch(() => null)
})
</script>

<template>
  <LostPage v-if="!book" />
  <div v-else class="wide">
    <div class="top">
      <div class="cover" :style="{ background: cloth(book.author), viewTransitionName: `book-${id}`, borderLeftWidth: spine(book).width / 4 + 'px' }"><span>{{ book.author }}</span><b>{{ book.title }}</b><span>{{ book.year }}</span></div>
      <div>
        <h1>{{ book.title }}</h1>
        <p class="by">{{ book.author }}, {{ book.year }}. {{ book.kind }}</p>
        <p class="soft">{{ readingTime(book.words) }} читання</p>
        <p class="go"><RouterLink v-if="goOn" class="button" :to="goOn">Читати далі</RouterLink><RouterLink :class="['button', { plain: goOn }]" :to="`/read/${id}/0`">{{ goOn ? 'Спочатку' : 'Читати' }}</RouterLink></p>
      </div>
    </div>
    <template v-if="facts">
      <section v-if="facts.people.length > 1 && book.chapters.length > 3">
        <h2>Хто де з’являється</h2>
        <PeopleChart :people="facts.people" :chapters="book.chapters" :book="id" />
      </section>
      <section v-if="facts.words.length">
        <h2>Слова цієї книги</h2>
        <p class="soft">Тут вони трапляються значно частіше, ніж в інших.</p>
        <ul class="words"><li v-for="w in facts.words" :key="w"><RouterLink :to="`/word/${w}`">{{ w }}</RouterLink></li></ul>
      </section>
      <section v-if="similar.length">
        <h2>Близькі за словами</h2>
        <ul class="similar"><li v-for="b in similar" :key="b.id"><RouterLink :to="`/book/${b.id}`"><i :style="{ background: cloth(b.author) }"></i><span><b>{{ b.title }}</b><br />{{ b.author }}</span></RouterLink></li></ul>
      </section>
    </template>
    <section v-if="book.chapters.length > 1">
      <h2>{{ book.chapters.length }} {{ plural(book.chapters.length, 'розділ', 'розділи', 'розділів') }}</h2>
      <ol class="chapters"><li v-for="(c, i) in book.chapters" :key="i"><RouterLink :to="`/read/${id}/${i}`">{{ c }}</RouterLink></li></ol>
    </section>
    <p class="soft source">Текст: <a :href="book.source">Вікіджерела</a></p>
  </div>
</template>

<style scoped>
.top { display: flex; flex-wrap: wrap; gap: 36px; align-items: center; margin-top: 26px; }
.top > :last-child { flex: 1 1 320px; }
.cover { width: 190px; aspect-ratio: 2 / 3; border-radius: 4px 9px 9px 4px; border-left: 9px solid #0004; color: #fff; padding: 20px 14px; display: flex; flex-direction: column; justify-content: space-between; text-align: center; font-family: 'Literata Variable', serif; box-shadow: inset 0 0 0 7px transparent, inset 0 0 0 8px #ffd98a99, 5px 6px 0 -1px light-dark(#fff, #cfc7b3), 7px 9px 14px #0005; }
.cover b { font-size: 22px; line-height: 1.15; overflow-wrap: break-word; hyphens: auto; }
.cover span { font-size: 14px; }
.by { font-size: 19px; margin-top: 10px; }
.go { display: flex; gap: 10px; margin-top: 20px; }
section { margin-top: 44px; }
h2 { margin-bottom: 12px; }
.words { display: flex; flex-wrap: wrap; gap: 6px 18px; margin-top: 8px; font: 400 19px 'Literata Variable', serif; }
.similar { display: grid; grid-template-columns: repeat(auto-fill, minmax(230px, 1fr)); gap: 16px; }
.similar a { display: flex; gap: 14px; color: inherit; text-decoration: none; line-height: 1.3; }
.similar a:hover b { text-decoration: underline; }
.similar i { flex: none; width: 18px; height: 60px; border-radius: 3px; box-shadow: inset 3px 0 4px -3px #fff8; }
.chapters { columns: 260px; column-gap: 32px; }
.chapters li { padding: 3px 0; break-inside: avoid; }
.source { margin-top: 40px; font-size: 15px; }
</style>
