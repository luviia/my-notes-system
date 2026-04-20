<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'

import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()
const formRef = ref<FormInstance>()
const loading = ref(false)
const loginMode = ref<'user' | 'admin'>('user')

const form = reactive({
  username: '',
  password: '',
})

const rules: FormRules<typeof form> = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

const pageTitle = computed(() =>
  loginMode.value === 'admin' ? '管理员登录' : '用户登录',
)

const pageSubtitle = computed(() =>
  loginMode.value === 'admin'
    ? '管理员可查看用户总数、账号信息，并执行删除与密码重置。'
    : '登录后进入在线知识管理工作台，继续编辑笔记与查看知识图谱。',
)

async function handleSubmit() {
  if (!formRef.value) {
    return
  }

  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) {
    return
  }

  loading.value = true
  try {
    const result = await authStore.loginAction(form)

    if (loginMode.value === 'admin' && result.role !== 'admin') {
      authStore.logout()
      ElMessage.error('该账号不是管理员')
      return
    }

    ElMessage.success('登录成功')
    router.push(result.role === 'admin' ? '/admin/users' : '/workspace')
  } catch (error: any) {
    const message = error.response?.data?.error ?? '登录失败'
    ElMessage.error(message)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <main class="login-page">
    <section class="login-card">
      <header class="login-header">
        <p class="eyebrow">Graduate Design</p>
        <h1>在线知识管理系统</h1>
        <p class="subtitle">{{ pageSubtitle }}</p>
      </header>

      <div class="mode-switch">
        <button
          class="mode-button"
          :class="{ active: loginMode === 'user' }"
          type="button"
          @click="loginMode = 'user'"
        >
          用户登录
        </button>
        <button
          class="mode-button"
          :class="{ active: loginMode === 'admin' }"
          type="button"
          @click="loginMode = 'admin'"
        >
          管理员登录
        </button>
      </div>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        @submit.prevent="handleSubmit"
      >
        <el-form-item :label="pageTitle + '账号'" prop="username">
          <el-input v-model="form.username" placeholder="请输入用户名" />
        </el-form-item>

        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            placeholder="请输入密码"
            @keyup.enter="handleSubmit"
          />
        </el-form-item>

        <el-button class="submit-button" type="primary" :loading="loading" @click="handleSubmit">
          {{ pageTitle }}
        </el-button>
      </el-form>

      <footer class="login-footer">
        <template v-if="loginMode === 'user'">
          <span>还没有账号？</span>
          <el-button link type="primary" @click="router.push('/register')">立即注册</el-button>
        </template>
        <template v-else>
          <span>默认管理员可通过环境变量 `ADMIN_USERNAME` / `ADMIN_PASSWORD` 配置。</span>
        </template>
      </footer>
    </section>
  </main>
</template>

<style scoped>
.login-page {
  min-height: 100vh;
  display: grid;
  place-items: center;
  padding: 24px;
  background:
    radial-gradient(circle at top, rgba(29, 78, 216, 0.18), transparent 40%),
    linear-gradient(135deg, #f8fafc 0%, #e2e8f0 100%);
}

.login-card {
  width: min(100%, 460px);
  padding: 32px;
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.92);
  box-shadow: 0 24px 60px rgba(15, 23, 42, 0.14);
}

.login-header {
  margin-bottom: 24px;
}

.eyebrow {
  margin: 0 0 8px;
  font-size: 12px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: #2563eb;
}

.login-header h1 {
  margin: 0;
  font-size: 30px;
  color: #0f172a;
}

.subtitle {
  margin: 10px 0 0;
  color: #475569;
  line-height: 1.6;
}

.mode-switch {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 10px;
  margin-bottom: 20px;
  padding: 6px;
  border-radius: 16px;
  background: #eff6ff;
}

.mode-button {
  border: none;
  border-radius: 12px;
  padding: 12px 14px;
  background: transparent;
  color: #1e3a8a;
  cursor: pointer;
  transition: 0.2s ease;
}

.mode-button.active {
  background: #2563eb;
  color: #ffffff;
  box-shadow: 0 12px 30px rgba(37, 99, 235, 0.2);
}

.submit-button {
  width: 100%;
  margin-top: 8px;
}

.login-footer {
  margin-top: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #475569;
  text-align: center;
}
</style>
