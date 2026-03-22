<template>
  <div class="groups-page">
    <div class="toolbar">
      <el-button type="primary" @click="showAddDialog = true">
        <el-icon><Plus /></el-icon>
        添加分组
      </el-button>
    </div>
    
    <el-table :data="groups" v-loading="loading" stripe>
      <el-table-column prop="name" label="名称" min-width="150" />
      <el-table-column prop="description" label="描述" min-width="200" />
      <el-table-column prop="created_at" label="创建时间" width="180">
        <template #default="{ row }">
          {{ formatDate(row.created_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="150">
        <template #default="{ row }">
          <el-button type="primary" link @click="editGroup(row)">编辑</el-button>
          <el-button type="danger" link @click="deleteGroup(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    
    <el-dialog
      v-model="showAddDialog"
      :title="editMode ? '编辑分组' : '添加分组'"
      width="500px"
      @close="resetForm"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item prop="name" label="名称">
          <el-input v-model="form.name" placeholder="分组名称" />
        </el-form-item>
        <el-form-item prop="description" label="描述">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="描述说明" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" @click="saveGroup">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'
import { Plus } from '@element-plus/icons-vue'

const groups = ref([])
const loading = ref(false)

const showAddDialog = ref(false)
const editMode = ref(false)
const editId = ref(null)
const formRef = ref()
const form = reactive({
  name: '',
  description: ''
})
const rules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }]
}

async function loadGroups() {
  loading.value = true
  try {
    const res = await api.get('/groups')
    groups.value = res.data
  } finally {
    loading.value = false
  }
}

function editGroup(group) {
  editMode.value = true
  editId.value = group.id
  Object.assign(form, {
    name: group.name,
    description: group.description
  })
  showAddDialog.value = true
}

async function deleteGroup(group) {
  await ElMessageBox.confirm(`确定要删除分组 "${group.name}" 吗？`, '提示', {
    type: 'warning'
  })
  
  await api.delete(`/groups/${group.id}`)
  ElMessage.success('删除成功')
  loadGroups()
}

async function saveGroup() {
  await formRef.value.validate()
  
  if (editMode.value) {
    await api.put(`/groups/${editId.value}`, form)
    ElMessage.success('更新成功')
  } else {
    await api.post('/groups', form)
    ElMessage.success('添加成功')
  }
  
  showAddDialog.value = false
  loadGroups()
}

function resetForm() {
  editMode.value = false
  editId.value = null
  Object.assign(form, { name: '', description: '' })
}

function formatDate(dateStr) {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

onMounted(() => {
  loadGroups()
})
</script>

<style scoped>
.groups-page {
  background: #fff;
  padding: 20px;
  border-radius: 4px;
}

.toolbar {
  margin-bottom: 20px;
}
</style>
