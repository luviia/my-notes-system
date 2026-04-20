import { createRouter, createWebHistory } from 'vue-router'

import { getRole, getToken } from '../utils/token'
import AdminUsersView from '../views/AdminUsersView.vue'
import GraphView from '../views/GraphView.vue'
import LoginView from '../views/LoginView.vue'
import RegisterView from '../views/RegisterView.vue'
import WorkspaceView from '../views/WorkspaceView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'root',
      component: LoginView,
    },
    {
      path: '/login',
      name: 'login',
      component: LoginView,
      meta: { guestOnly: true },
    },
    {
      path: '/register',
      name: 'register',
      component: RegisterView,
      meta: { guestOnly: true },
    },
    {
      path: '/workspace',
      name: 'workspace',
      component: WorkspaceView,
      meta: { requiresAuth: true, requiresRole: 'user' },
    },
    {
      path: '/graph',
      name: 'graph',
      component: GraphView,
      meta: { requiresAuth: true, requiresRole: 'user' },
    },
    {
      path: '/admin/users',
      name: 'admin-users',
      component: AdminUsersView,
      meta: { requiresAuth: true, requiresRole: 'admin' },
    },
  ],
})

router.beforeEach((to) => {
  const token = getToken()
  const role = getRole()

  if (to.name === 'root') {
    if (!token) {
      return { name: 'login' }
    }
    return role === 'admin' ? { name: 'admin-users' } : { name: 'workspace' }
  }

  if (to.meta.requiresAuth && !token) {
    return { name: 'login' }
  }

  if (to.meta.guestOnly && token) {
    return role === 'admin' ? { name: 'admin-users' } : { name: 'workspace' }
  }

  if (to.meta.requiresRole && role !== to.meta.requiresRole) {
    return role === 'admin' ? { name: 'admin-users' } : { name: 'workspace' }
  }

  return true
})

export default router
