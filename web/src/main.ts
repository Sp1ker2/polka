import '@fontsource-variable/golos-text'
import '@fontsource-variable/literata'
import './style.css'
import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import SearchPage from './pages/SearchPage.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', component: SearchPage },
    { path: '/book/:id', component: () => import('./pages/BookPage.vue') },
    { path: '/read/:id/:chapter(\\d+)', component: () => import('./pages/ReadPage.vue') },
    { path: '/word/:word', component: () => import('./pages/WordPage.vue') },
    { path: '/guess', component: () => import('./pages/GuessPage.vue') },
    { path: '/:rest(.*)', component: () => import('./pages/LostPage.vue') },
  ],
  scrollBehavior: (to, from, saved) => saved ?? (to.path === from.path || to.hash ? undefined : { top: 0 }),
})
if (import.meta.env.VITE_DEMO) (await import('./demo/start')).start()
createApp(App).use(router).mount('#app')
