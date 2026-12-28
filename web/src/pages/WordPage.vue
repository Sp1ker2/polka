<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute } from 'vue-router'
import { books, get, type Used } from '../api'
import { number, plural } from '../text'

const word = useRoute().params.word as string
const used = ref<Used | null>(null)
const failed = ref('')
// Books are long and short, so we count for every ten thousand words.
const rows = computed(() => (used.value?.books ?? []).map((b) => ({ book: books.value[b.book]!, count: b.count, rate: (b.count / books.value[b.book]!.words) * 10_000 })).sort((a, b) => b.rate - a.rate).slice(0, 15))
onMounted(async () => {
  document.title = `${word} — Полка`
  try {
    used.value = await get<Used>('word', { w: word })
  } catch (e) {
    failed.value = (e as Error).message
  }
})
</script>

<template>
  <div class="wide">
    <h1>{{ used?.word ?? word }}</h1>
    <p v-if="failed" class="lead">{{ failed }}. <RouterLink :to="{ path: '/', query: { q: word } }">Поискать похожие</RouterLink></p>
    <template v-if="used">
      <p class="lead">{{ number(used.total) }} {{ plural(used.total, 'раз', 'раза', 'раз') }} в {{ used.books.length }} {{ plural(used.books.length, 'произведении', 'произведениях', 'произведениях') }}. <RouterLink :to="{ path: '/', query: { q: used.word } }">Показать места</RouterLink></p>
      <h2>Где оно чаще всего</h2>
      <p class="soft">На каждые 10 000 слов книги</p>
      <table>
        <tbody>
          <tr v-for="r in rows" :key="r.book.id" :title="`${r.book.author}. ${r.book.title}: ${r.count} ${plural(r.count, 'раз', 'раза', 'раз')}`">
            <th scope="row"><RouterLink :to="`/book/${r.book.id}`">{{ r.book.title }}</RouterLink></th>
            <td><i :style="{ width: `calc((100% - 60px) * ${r.rate / rows[0]!.rate})` }"></i>{{ r.rate.toFixed(1).replace('.', ',') }}</td>
          </tr>
        </tbody>
      </table>
      <h2>В каких формах</h2>
      <ul><li v-for="f in used.forms" :key="f.text">{{ f.text }} <span class="soft">{{ number(f.count) }}</span></li></ul>
    </template>
  </div>
</template>

<style scoped>
h1 { margin-top: 26px; }
h2 { margin-top: 38px; }
.lead { font-size: 19px; margin-top: 10px; }
table { width: 100%; margin-top: 12px; border-collapse: collapse; }
th { width: 1%; min-width: 130px; max-width: 280px; text-align: right; font-weight: 400; padding: 4px 14px 4px 0; line-height: 1.2; }
th a { color: inherit; text-decoration: none; }
th a:hover { text-decoration: underline; }
td { font-variant-numeric: tabular-nums; white-space: nowrap; }
tr:hover i { filter: brightness(1.15); }
i { display: inline-block; vertical-align: middle; height: 16px; min-width: 2px; background: var(--bar); border-radius: 0 4px 4px 0; margin-right: 8px; }
ul { display: flex; flex-wrap: wrap; gap: 4px 22px; margin-top: 10px; font-family: 'Literata Variable', serif; }
@media (min-width: 700px) { th { white-space: nowrap; } }
</style>
