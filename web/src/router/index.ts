import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/login',
      name: 'Login',
      component: () => import('@/views/Login.vue'),
      meta: { requiresAuth: false },
    },
    {
      path: '/register',
      name: 'Register',
      component: () => import('@/views/Register.vue'),
      meta: { requiresAuth: false },
    },
    {
      path: '/',
      component: () => import('@/layouts/MainLayout.vue'),
      meta: { requiresAuth: true },
      children: [
        {
          path: '',
          name: 'Dashboard',
          component: () => import('@/views/Dashboard.vue'),
        },
        {
          path: 'jobs',
          name: 'Jobs',
          component: () => import('@/views/Jobs.vue'),
        },
        {
          path: 'files',
          name: 'Files',
          component: () => import('@/views/Files.vue'),
        },
        {
          path: 'terminal',
          name: 'Terminal',
          component: () => import('@/views/Terminal.vue'),
        },
        {
          path: 'profile',
          name: 'Profile',
          component: () => import('@/views/Profile.vue'),
        },
        {
          path: 'admin/users',
          name: 'AdminUsers',
          component: () => import('@/views/admin/Users.vue'),
          meta: { requiresAdmin: true },
        },
        {
          path: 'admin/nodes',
          name: 'AdminNodes',
          component: () => import('@/views/admin/Nodes.vue'),
          meta: { requiresAdmin: true },
        },
        {
          path: 'admin/audit-logs',
          name: 'AdminAuditLogs',
          component: () => import('@/views/admin/AuditLogs.vue'),
          meta: { requiresAdmin: true },
        },
      ],
    },
  ],
})

router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('access_token')
  if (to.meta.requiresAuth !== false && !token) {
    next('/login')
  } else if (to.meta.requiresAuth === false && token) {
    next('/')
  } else {
    next()
  }
})

export default router
