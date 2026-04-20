<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'

import { deleteAdminUser, getAdminUsers, resetAdminUserPassword, type AdminUser } from '../api/admin'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const authStore = useAuthStore()

const loading = ref(false)
const users = ref<AdminUser[]>([])
const total = ref(0)
const currentAdminId = ref<number | null>(null)

const normalUsers = computed(() => users.value.filter((user) => user.role === 'user'))

async function loadUsers() {
  loading.value = true
  try {
    const response = await getAdminUsers()
    users.value = response.data.users
    total.value = response.data.total
    currentAdminId.value = response.data.current_admin_id
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '获取用户列表失败')
  } finally {
    loading.value = false
  }
}

function handleLogout() {
  authStore.logout()
  router.push('/login')
}

async function handleDelete(user: AdminUser) {
  try {
    await ElMessageBox.confirm(`确认删除用户 “${user.username}” 吗？`, '删除用户', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消',
    })
  } catch {
    return
  }

  try {
    await deleteAdminUser(user.id)
    ElMessage.success('用户删除成功')
    await loadUsers()
  } catch (error: any) {
    ElMessage.error(error.response?.data?.error ?? '删除用户失败')
  }
}

async function handleResetPassword(user: AdminUser) {
  try {
    const { value } = await ElMessageBox.prompt(`为用户 “${user.username}” 设置新密码`, '重置密码', {
      inputType: 'password',
      inputPattern: /^.{6,}$/,
      inputErrorMessage: '密码至少 6 位',
      confirmButtonText: '重置',
      cancelButtonText: '取消',
    })

    await resetAdminUserPassword(user.id, value)
    ElMessage.success('密码重置成功')
  } catch (error: any) {
    if (error === 'cancel' || error === 'close') {
      return
    }
    ElMessage.error(error.response?.data?.error ?? '密码重置失败')
  }
}

onMounted(() => {
  void loadUsers()
})
</script>

<template>
  <main class="admin-page">
    <header class="admin-header">
      <div>
        <p class="eyebrow">Admin Console</p>
        <h1>管理员用户管理</h1>
        <p class="subtitle">当前管理员：{{ authStore.username || 'admin' }}</p>
      </div>

      <div class="header-actions">
        <el-button :loading="loading" @click="loadUsers">刷新数据</el-button>
        <el-button type="danger" plain @click="handleLogout">退出登录</el-button>
      </div>
    </header>

    <section class="summary-grid">
      <article class="summary-card">
        <span>用户总数</span>
        <strong>{{ total }}</strong>
      </article>
      <article class="summary-card">
        <span>普通用户</span>
        <strong>{{ normalUsers.length }}</strong>
      </article>
      <article class="summary-card">
        <span>管理员数量</span>
        <strong>{{ users.length - normalUsers.length }}</strong>
      </article>
    </section>

    <section class="table-shell">
      <el-table v-loading="loading" :data="users" stripe>
        <el-table-column prop="id" label="ID" width="90" />
        <el-table-column prop="username" label="账号" min-width="180" />
        <el-table-column prop="role" label="角色" width="120">
          <template #default="{ row }">
            <el-tag :type="row.role === 'admin' ? 'danger' : 'info'">
              {{ row.role === 'admin' ? '管理员' : '普通用户' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="注册时间" min-width="180" />
        <el-table-column label="操作" width="260" fixed="right">
          <template #default="{ row }">
            <div class="action-group">
              <el-button
                size="small"
                @click="handleResetPassword(row)"
                :disabled="row.role === 'admin' || row.id === currentAdminId"
              >
                重置密码
              </el-button>
              <el-button
                size="small"
                type="danger"
                @click="handleDelete(row)"
                :disabled="row.role === 'admin' || row.id === currentAdminId"
              >
                删除账号
              </el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
    </section>
  </main>
</template>

<style scoped>
.admin-page {
  min-height: 100vh;
  padding: 24px;
  background:
    radial-gradient(circle at top, rgba(14, 165, 233, 0.14), transparent 30%),
    linear-gradient(180deg, #f8fafc 0%, #eef6ff 100%);
}

.admin-header {
  max-width: 1400px;
  margin: 0 auto 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.eyebrow {
  margin: 0 0 8px;
  font-size: 12px;
  letter-spacing: 0.12em;
  text-transform: uppercase;
  color: #0284c7;
}

.admin-header h1 {
  margin: 0;
  font-size: clamp(28px, 3vw, 40px);
  color: #0f172a;
}

.subtitle {
  margin: 8px 0 0;
  color: #475569;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.summary-grid {
  max-width: 1400px;
  margin: 0 auto 20px;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 16px;
}

.summary-card {
  padding: 22px;
  border-radius: 22px;
  background: rgba(255, 255, 255, 0.92);
  box-shadow: 0 20px 45px rgba(15, 23, 42, 0.08);
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.summary-card span {
  color: #64748b;
}

.summary-card strong {
  font-size: 32px;
  color: #0f172a;
}

.table-shell {
  max-width: 1400px;
  margin: 0 auto;
  padding: 18px;
  border-radius: 24px;
  background: rgba(255, 255, 255, 0.92);
  box-shadow: 0 20px 45px rgba(15, 23, 42, 0.08);
}

.action-group {
  display: flex;
  gap: 8px;
}

@media (max-width: 900px) {
  .admin-page {
    padding: 16px;
  }

  .admin-header {
    flex-direction: column;
    align-items: flex-start;
  }

  .summary-grid {
    grid-template-columns: 1fr;
  }

  .header-actions,
  .action-group {
    flex-wrap: wrap;
  }
}
</style>
