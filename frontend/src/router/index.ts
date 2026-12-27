import { createRouter, createWebHistory } from 'vue-router'
import { currentUser, isSuperAdmin, loadCurrentUser, setViewMode } from '../lib/auth'
import HomeView from '../views/home/HomeView.vue'
import AuthView from '../views/auth/AuthView.vue'
import DashboardView from '../views/dashboard/beranda/DashboardView.vue'
import PracticeView from '../views/dashboard/latihan/PracticeView.vue'
import AdminOverviewView from '../views/dashboard/ringkasan/AdminOverviewView.vue'
import UserActivityView from '../views/dashboard/aktivitas/UserActivityView.vue'
import ManageUsersView from '../views/dashboard/pengguna/ManageUsersView.vue'
import CreateQuestionView from '../views/dashboard/soal/CreateQuestionView.vue'
import QuestionPackagesView from '../views/dashboard/banksoal/QuestionPackagesView.vue'
import SkdSettingsView from '../views/dashboard/pengaturan/SkdSettingsView.vue'
import ExamView from '../views/exam/ExamView.vue'
import ReviewView from '../views/dashboard/pembahasan/ReviewView.vue'
import LeaderboardView from '../views/dashboard/leaderboard/LeaderboardView.vue'
import PrivacyView from '../views/legal/PrivacyView.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  scrollBehavior(_to, _from, savedPosition) {
    if (savedPosition) return savedPosition
    return { top: 0, behavior: 'smooth' }
  },
  routes: [
    {
      path: '/',
      name: 'home',
      component: HomeView,
      meta: { layout: 'public' },
    },
    {
      path: '/login',
      name: 'login',
      component: AuthView,
      props: { initialMode: 'login' },
      meta: { layout: 'auth' },
    },
    {
      path: '/register',
      name: 'register',
      component: AuthView,
      props: { initialMode: 'register' },
      meta: { layout: 'auth' },
    },
    {
      path: '/leaderboard',
      name: 'leaderboard',
      component: LeaderboardView,
      meta: { layout: 'public', pageTitle: 'Adu Skor' },
    },
    {
      path: '/privacy',
      name: 'privacy',
      component: PrivacyView,
      meta: { layout: 'public', pageTitle: 'Kebijakan Privasi' },
    },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: DashboardView,
      meta: { requiresAuth: true, layout: 'dashboard', pageTitle: 'Beranda' },
    },
    {
      path: '/dashboard/latihan',
      name: 'dashboard-practice',
      component: PracticeView,
      meta: { requiresAuth: true, layout: 'dashboard', pageTitle: 'Tryout & Latihan' },
    },
    {
      path: '/dashboard/leaderboard',
      name: 'dashboard-leaderboard',
      component: LeaderboardView,
      meta: { requiresAuth: true, layout: 'dashboard', pageTitle: 'Adu Skor' },
    },
    {
      path: '/dashboard/soal',
      name: 'dashboard-soal',
      component: CreateQuestionView,
      meta: { requiresAuth: true, layout: 'dashboard', pageTitle: 'Soal' },
    },
    {
      path: '/dashboard/bank-soal',
      name: 'dashboard-bank-soal',
      component: QuestionPackagesView,
      meta: { requiresAuth: true, layout: 'dashboard', pageTitle: 'Bank Soal' },
    },
    {
      path: '/admin',
      name: 'admin-dashboard',
      component: AdminOverviewView,
      meta: { requiresAuth: true, requiresSuperAdmin: true, layout: 'dashboard', pageTitle: 'Ringkasan Admin' },
    },
    {
      path: '/admin/users',
      name: 'admin-users',
      component: ManageUsersView,
      meta: { requiresAuth: true, requiresSuperAdmin: true, layout: 'dashboard', pageTitle: 'Kelola Pengguna' },
    },
    {
      path: '/admin/monitoring',
      name: 'admin-monitoring',
      component: UserActivityView,
      meta: { requiresAuth: true, requiresSuperAdmin: true, layout: 'dashboard', pageTitle: 'Aktivitas Pengguna' },
    },
    {
      path: '/admin/soal',
      name: 'admin-soal',
      component: CreateQuestionView,
      meta: { requiresAuth: true, requiresSuperAdmin: true, layout: 'dashboard', pageTitle: 'Soal' },
    },
    {
      path: '/admin/questions',
      name: 'admin-questions',
      component: QuestionPackagesView,
      meta: { requiresAuth: true, requiresSuperAdmin: true, layout: 'dashboard', pageTitle: 'Bank Soal' },
    },
    {
      path: '/admin/settings',
      name: 'admin-settings',
      component: SkdSettingsView,
      meta: { requiresAuth: true, requiresSuperAdmin: true, layout: 'dashboard', pageTitle: 'Pengaturan SKD' },
    },
    {
      path: '/admin/:pathMatch(.*)*',
      redirect: '/admin',
      meta: { requiresAuth: true, requiresSuperAdmin: true },
    },
    {
      path: '/exam/:id',
      name: 'exam',
      component: ExamView,
      meta: { requiresAuth: true, layout: 'focus' },
    },
    {
      path: '/review/:id',
      name: 'review',
      component: ReviewView,
      meta: { requiresAuth: true, layout: 'dashboard', pageTitle: 'Pembahasan' },
    },
  ],
})

router.beforeEach(async (to) => {
  const isAdminRoute = Boolean(to.meta.requiresSuperAdmin) || to.path === '/admin' || to.path.startsWith('/admin/')
  const needsAuth = Boolean(to.meta.requiresAuth) || isAdminRoute

  // After Google OAuth redirect, force-refresh user profile so stale localStorage cache is replaced.
  const isGoogleReturn = to.query.auth === 'google'
  await loadCurrentUser(isGoogleReturn)

  if (isGoogleReturn) {
    const { auth: _ignored, ...restQuery } = to.query
    if (needsAuth && !currentUser.value) {
      setViewMode('user')
      return { name: 'login', query: { next: to.path }, replace: true }
    }
    return { path: to.path, query: restQuery, replace: true }
  }

  if (needsAuth && !currentUser.value) {
    setViewMode('user')
    return { name: 'login', query: { next: to.fullPath } }
  }
  if (isAdminRoute && !isSuperAdmin.value) {
    setViewMode('user')
    return { name: 'dashboard' }
  }
  if ((to.name === 'login' || to.name === 'register') && currentUser.value) {
    return { name: 'dashboard' }
  }
  if (isAdminRoute && isSuperAdmin.value) {
    setViewMode('admin')
  } else if (to.path.startsWith('/dashboard') && isSuperAdmin.value) {
    setViewMode('user')
  } else if (!isSuperAdmin.value) {
    setViewMode('user')
  }
  return true
})

export default router
