<template>
  <div class="admin-users">
    <div class="page-header">
      <h3>用户管理</h3>
      <el-button type="primary" @click="showCreateDialog">创建用户</el-button>
    </div>

    <el-table :data="users" stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="username" label="用户名" width="150" />
      <el-table-column label="角色" width="80">
        <template #default="{ row }">
          <el-tag :type="roleType(row.role)" size="small">{{ roleName(row.role) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="存储用量" width="200">
        <template #default="{ row }">
          {{ formatSize(row.storage_used) }}
          <template v-if="row.storage_limit > 0">
            / {{ formatSize(row.storage_limit) }}
          </template>
          <template v-else>/ 无限</template>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.disabled ? 'danger' : 'success'" size="small">
            {{ row.disabled ? '已禁用' : '正常' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="创建时间" width="170">
        <template #default="{ row }">{{ new Date(row.created_at).toLocaleString('zh-CN') }}</template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="showEditDialog(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Create/Edit Dialog -->
    <el-dialog v-model="dialogVisible" :title="editingUser ? '编辑用户' : '创建用户'" width="480px">
      <el-form label-width="100px">
        <el-form-item label="用户名">
          <el-input v-model="form.username" :disabled="!!editingUser" />
        </el-form-item>
        <el-form-item label="密码">
          <el-input v-model="form.password" type="password" :placeholder="editingUser ? '留空则不修改' : '请输入密码'" show-password />
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="form.role">
            <el-option label="管理员" :value="0" />
            <el-option label="用户" :value="1" />
            <el-option label="访客" :value="2" />
          </el-select>
        </el-form-item>
        <el-form-item label="存储限制">
          <el-input-number v-model="form.storage_limit" :min="0" :step="1048576" placeholder="0=无限" style="width: 100%" />
          <span style="margin-left: 8px; font-size: 12px; color: #909399;">0 = 无限，单位：字节</span>
        </el-form-item>
        <el-form-item label="禁用" v-if="editingUser">
          <el-switch v-model="form.disabled" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleSave" :loading="saving">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { getUsers, createUser, updateUser, deleteUser, type UserItem } from '@/api/admin'

const users = ref<UserItem[]>([])
const loading = ref(false)
const saving = ref(false)
const dialogVisible = ref(false)
const editingUser = ref<UserItem | null>(null)

const form = ref({
  username: '',
  password: '',
  role: 1,
  storage_limit: 0,
  disabled: false,
})

onMounted(() => fetchUsers())

async function fetchUsers() {
  loading.value = true
  try {
    const data = await getUsers(1, 100)
    users.value = data.content
  } finally {
    loading.value = false
  }
}

function showCreateDialog() {
  editingUser.value = null
  form.value = { username: '', password: '', role: 1, storage_limit: 0, disabled: false }
  dialogVisible.value = true
}

function showEditDialog(user: UserItem) {
  editingUser.value = user
  form.value = {
    username: user.username,
    password: '',
    role: user.role,
    storage_limit: user.storage_limit,
    disabled: user.disabled,
  }
  dialogVisible.value = true
}

async function handleSave() {
  saving.value = true
  try {
    if (editingUser.value) {
      const updates: Record<string, any> = { role: form.value.role, storage_limit: form.value.storage_limit, disabled: form.value.disabled }
      if (form.value.password) updates.password = form.value.password
      await updateUser(editingUser.value.id, updates)
      ElMessage.success('用户已更新')
    } else {
      if (!form.value.username || !form.value.password) {
        ElMessage.warning('用户名和密码不能为空')
        saving.value = false
        return
      }
      await createUser({ username: form.value.username, password: form.value.password, role: form.value.role, storage_limit: form.value.storage_limit })
      ElMessage.success('用户已创建')
    }
    dialogVisible.value = false
    fetchUsers()
  } catch { /* handled */ }
  finally { saving.value = false }
}

async function handleDelete(id: number) {
  try {
    await ElMessageBox.confirm('确定删除此用户？', '确认删除', { type: 'warning' })
    await deleteUser(id)
    ElMessage.success('用户已删除')
    fetchUsers()
  } catch { /* cancelled */ }
}

function roleType(role: number): string {
  return role === 0 ? 'danger' : role === 2 ? 'info' : ''
}

function roleName(role: number): string {
  return role === 0 ? '管理员' : role === 2 ? '访客' : '用户'
}

function formatSize(bytes: number): string {
  if (!bytes || bytes === 0) return '0 B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
  return (bytes / (1024 * 1024 * 1024)).toFixed(2) + ' GB'
}
</script>

<style scoped>
.admin-users h3 {
  margin-bottom: 0;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}

.page-header h3 {
  font-size: 20px;
  margin: 0;
}
</style>
