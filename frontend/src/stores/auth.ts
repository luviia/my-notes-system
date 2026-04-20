import { computed, ref } from 'vue'
import { defineStore } from 'pinia'

import { login, type LoginPayload } from '../api/auth'
import { getToken, removeToken, setToken } from '../utils/token'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(getToken())

  const isLoggedIn = computed(() => Boolean(token.value))

  async function loginAction(payload: LoginPayload) {
    const response = await login(payload)
    token.value = response.data.token
    setToken(response.data.token)
    return response.data
  }

  function logout() {
    token.value = ''
    removeToken()
  }

  return {
    token,
    isLoggedIn,
    loginAction,
    logout,
  }
})
