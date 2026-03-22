<template>
  <div class="users-page">
    <div class="toolbar">
      <el-button type="primary" @click="showAddDialog = true">
        <el-icon><Plus /></el-icon>
        添加用户
      </el-button>
    </div>
    
    <el-table :data="users" v-loading="loading" stripe>
      <el-table-column prop="username" label="用户名" width="150" />
      <el-table-column prop="nickname" label="昵称" width="150" />
      <el-table-column prop="email" label="邮箱" min-width="180" />
      <el-table-column prop="role" label="角色" width="100">
        <template #default="{ row }">
          <el-tag :type="row.role === 'admin' ? 'danger' : 'info'" size="small">
            {{ row.role === 'admin' ? '管理员' : '普通用户' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180">
        <template #default="{ row }">
          {{ formatDate(row.created_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button type="primary" link @click="editUser(row)">编辑</el-button>
          <el-button 
            type="warning" 
            link 
            @click="toggleStatus(row)"
            :disabled="row.id === currentUserId"
          >
            {{ row.status === 1 ? '禁用' : '启用' }}
          </el-button>
          <el-button 
            type="danger" 
            link 
            @click="deleteUser(row)"
            :disabled="row.id === currentUserId"
          >
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    
    <el-dialog v-model="showAddDialog" :title="editMode ? '编辑用户' : '添加用户'" width="500px">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item prop="username" label="用户名">
          <el-input v-model="form.username" :disabled="editMode" placeholder="用户名" />
        </el-form-item>
        <el-form-item v-if="!editMode" prop="password" label="密码">
          <el-input v-model="form.password" type="password" show-password placeholder="密码" />
        </el-form-item>
        <el-form-item prop="nickname" label="昵称">
          <el-input v-model="form.nickname" placeholder="昵称" />
        </el-form-item>
        <el-form-item prop="email" label="邮箱">
          <el-input v-model="form.email" placeholder="邮箱" />
        </el-form-item>
        <el-form-item prop="role" label="角色">
          <el-select v-model="form.role">
            <el-option label="普通用户" value="user" />
            <el-option label="管理员" value="admin" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" @click="saveUser">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'
import { useUserStore } from '@/stores/user'
import { Plus } from '@element-plus/icons-vue'

const userStore = useUserStore()
const currentUserId = computed(() => {
  // 从 token 解析或存储中获取
  return null // TODO: 实现获取当前用户ID
})

const users = ref([])
const loading = ref(false)
const showAddDialog = ref(false)
const editMode = ref(false)
const editId = ref(null)
const formRef = ref()

const form = reactive({
  username: '',
  password: '',
  nickname: '',
  email: '',
  role: 'user'
})

const rules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 50, message: '用户名长度 3-50 个字符', trigger: 'blur' }
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少 6 个字符', trigger: 'blur' }
  ]
}

async function loadUsers() {
  loading.value = true
  try {
    const res = await api.get('/admin/users')
    users.value = res.data
  } finally {
    loading.value = false
  }
}

function editUser(user) {
  editMode.value = true
  editId.value = user.id
  Object.assign(form, {
    username: user.username,
    nickname: user.nickname,
    email: user.email,
    role: user.role
  })
  showAddDialog.value = true
}

async function toggleStatus(user) {
  const newStatus = user.status === 1 ? 0 : 1
  await api.put(`/admin/users/${user.id}`, { status: newStatus })
  ElMessage.success(newStatus === 1 ? '已启用' : '已禁用')
  loadUsers()
}

async function deleteUser(user) {
  await ElMessageBox.confirm(`确定要删除用户 "${user.username}" 吗？`, '提示', { type: 'warning' })
  await api.delete(`/admin/users/${user.id}`)
  ElMessage.success('删除成功')
  loadUsers()
}

async function saveUser() {
  await formRef.value.validate()
  
  if (editMode.value) {
    await api.put(`/admin/users/${editId.value}`, form)
    ElMessage.success('更新成功')
  } else {
    await api.post('/auth/register', form)
    ElMessage.success('添加成功')
  }
  
  showAddDialog.value = false
  loadUsers()
}

function formatDate(dateStr) {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

onMounted(() => loadUsers())
</script>

<style scoped>
.users-page { background: #fff; padding: 20px; border-radius: 4px; }
.toolbar { margin-bottom: 20px; }
</style>
