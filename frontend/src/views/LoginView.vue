<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance, FormRules } from 'element-plus'

import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()
const formRef = ref<FormInstance>()
const loading = ref(false)

const form = reactive({
  username: '',
  password: '',
})

const rules: FormRules<typeof form> = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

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
    await authStore.loginAction(form)
    ElMessage.success('登录成功')
    router.push('/workspace')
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
        <h1>在线笔记系统</h1>
        <p class="subtitle">先完成登录闭环，再继续接文件夹、笔记和图谱。</p>
      </header>

      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-position="top"
        @submit.prevent="handleSubmit"
      >
        <el-form-item label="用户名" prop="username">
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
          登录
        </el-button>
      </el-form>

      <footer class="login-footer">
        <span>还没有账号？</span>
        <el-button link type="primary" @click="router.push('/register')">立即注册</el-button>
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
  width: min(100%, 420px);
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
}
</style>
