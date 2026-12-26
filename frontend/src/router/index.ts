import { createRouter, createWebHistory } from 'vue-router'
import { currentUser, loadCurrentUser } from '../lib/auth'
import HomeView from '../views/HomeView.vue'
import AuthView from '../views/AuthView.vue'
import DashboardView from '../views/DashboardView.vue'
import ExamView from '../views/ExamView.vue'
import ReviewView from '../views/ReviewView.vue'
import LeaderboardView from '../views/LeaderboardView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'home', component: HomeView },
    { path: '/login', name: 'login', component: AuthView, props: { initialMode: 'login' } },
    { path: '/register', name: 'register', component: AuthView, props: { initialMode: 'register' } },
    { path: '/leaderboard', name: 'leaderboard', component: LeaderboardView },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: DashboardView,
      meta: { requiresAuth: true },
    },
    {
      path: '/exam/:id',
      name: 'exam',
      component: ExamView,
      meta: { requiresAuth: true, focusMode: true },
    },
    {
      path: '/review/:id',
      name: 'review',
      component: ReviewView,
      meta: { requiresAuth: true },
    },
  ],
})

router.beforeEach(async (to) => {
  await loadCurrentUser()
  if (to.meta.requiresAuth && !currentUser.value) {
    return { name: 'login', query: { next: to.fullPath } }
  }
  if ((to.name === 'login' || to.name === 'register') && currentUser.value) {
    return { name: 'dashboard' }
  }
  return true
})

export default router
