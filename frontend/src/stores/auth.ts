import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { login, type LoginPayload } from '../api/auth'
import { clearSession, getRole, getToken, getUsername, setRole, setToken, setUsername } from '../utils/token'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(getToken())
  const role = ref(getRole())
  const username = ref(getUsername())

  const isLoggedIn = computed(() => Boolean(token.value))
  const isAdmin = computed(() => role.value === 'admin')

  async function loginAction(payload: LoginPayload) {
    const response = await login(payload)
    token.value = response.data.token
    role.value = response.data.role
    username.value = response.data.username
    setToken(response.data.token)
    setRole(response.data.role)
    setUsername(response.data.username)
    return response.data
  }

  function logout() {
    token.value = ''
    role.value = ''
    username.value = ''
    clearSession()
  }

  return {
    token,
    role,
    username,
    isLoggedIn,
    isAdmin,
    loginAction,
    logout,
  }
})
