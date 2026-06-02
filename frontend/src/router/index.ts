import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'Home',
      component: () => import('@/pages/Home.vue'),
    },
    {
      path: '/gallery',
      name: 'Gallery',
      component: () => import('@/pages/Gallery.vue'),
    },
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/pages/Login.vue'),
    },
    {
      path: '/admin',
      component: () => import('@/components/AdminLayout.vue'),
      meta: { requiresAdmin: true },
      children: [
        {
          path: '',
          redirect: '/admin/dashboard',
        },
        {
          path: 'dashboard',
          name: 'AdminDashboard',
          component: () => import('@/pages/admin/Dashboard.vue'),
          meta: { requiresAdmin: true },
        },
        {
          path: 'images',
          name: 'AdminImages',
          component: () => import('@/pages/admin/Images.vue'),
          meta: { requiresAdmin: true },
        },
        {
          path: 'users',
          name: 'AdminUsers',
          component: () => import('@/pages/admin/Users.vue'),
          meta: { requiresAdmin: true },
        },
        {
          path: 'settings',
          name: 'AdminSettings',
          component: () => import('@/pages/admin/Settings.vue'),
          meta: { requiresAdmin: true },
        },
      ],
    },
  ],
})

router.beforeEach(async (to) => {
  if (!to.matched.some((record) => record.meta.requiresAdmin)) {
    return true
  }

  const auth = useAuthStore()
  if (auth.token && !auth.user) {
    await auth.checkAuth()
  }

  if (!auth.isLoggedIn) {
    return {
      path: '/login',
      query: { redirect: to.fullPath },
    }
  }

  if (!auth.isAdmin) {
    return '/'
  }

  return true
})

export default router
