<template>
  <div class="hosts-page">
    <!-- 工具栏 -->
    <div class="toolbar">
      <el-button type="primary" @click="showAddDialog = true">
        <el-icon><Plus /></el-icon>
        添加主机
      </el-button>
      
      <el-input
        v-model="searchText"
        placeholder="搜索主机名或地址"
        style="width: 300px"
        clearable
        @clear="loadHosts"
        @keyup.enter="loadHosts"
      >
        <template #append>
          <el-button icon="Search" @click="loadHosts" />
        </template>
      </el-input>
    </div>
    
    <!-- 主机列表 -->
    <el-table :data="hosts" v-loading="loading" stripe>
      <el-table-column prop="name" label="名称" min-width="120" />
      <el-table-column prop="host" label="地址" min-width="150" />
      <el-table-column prop="port" label="端口" width="80" />
      <el-table-column prop="user" label="用户" width="100" />
      <el-table-column prop="auth_type" label="认证方式" width="100">
        <template #default="{ row }">
          <el-tag :type="row.auth_type === 'key' ? 'success' : 'info'" size="small">
            {{ row.auth_type === 'key' ? '密钥' : '密码' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="group" label="分组" width="120">
        <template #default="{ row }">
          {{ row.group?.name || '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="80">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="220" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link @click="openTerminal(row)">
            <el-icon><Monitor /></el-icon>
            终端
          </el-button>
          <el-button type="primary" link @click="testConnection(row)">
            测试
          </el-button>
          <el-button type="primary" link @click="editHost(row)">
            编辑
          </el-button>
          <el-button type="danger" link @click="deleteHost(row)">
            删除
          </el-button>
        </template>
      </el-table-column>
    </el-table>
    
    <!-- 分页 -->
    <div class="pagination">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next"
        @size-change="loadHosts"
        @current-change="loadHosts"
      />
    </div>
    
    <!-- 添加/编辑对话框 -->
    <el-dialog
      v-model="showAddDialog"
      :title="editMode ? '编辑主机' : '添加主机'"
      width="600px"
      @close="resetForm"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px">
        <el-form-item prop="name" label="名称">
          <el-input v-model="form.name" placeholder="主机名称" />
        </el-form-item>
        
        <el-form-item prop="host" label="地址">
          <el-input v-model="form.host" placeholder="IP 或域名" />
        </el-form-item>
        
        <el-form-item prop="port" label="端口">
          <el-input-number v-model="form.port" :min="1" :max="65535" />
        </el-form-item>
        
        <el-form-item prop="user" label="用户名">
          <el-input v-model="form.user" placeholder="SSH 用户名" />
        </el-form-item>
        
        <el-form-item prop="auth_type" label="认证方式">
          <el-radio-group v-model="form.auth_type">
            <el-radio value="password">密码</el-radio>
            <el-radio value="key">密钥</el-radio>
          </el-radio-group>
        </el-form-item>
        
        <el-form-item v-if="form.auth_type === 'password'" prop="password" label="密码">
          <el-input v-model="form.password" type="password" show-password placeholder="SSH 密码" />
        </el-form-item>
        
        <template v-else>
          <el-form-item prop="private_key" label="私钥">
            <el-input
              v-model="form.private_key"
              type="textarea"
              :rows="5"
              placeholder="粘贴私钥内容"
            />
          </el-form-item>
          
          <el-form-item prop="passphrase" label="私钥密码">
            <el-input v-model="form.passphrase" type="password" show-password placeholder="可选" />
          </el-form-item>
        </template>
        
        <el-form-item prop="group_id" label="分组">
          <el-select v-model="form.group_id" placeholder="选择分组" clearable>
            <el-option
              v-for="group in groups"
              :key="group.id"
              :label="group.name"
              :value="group.id"
            />
          </el-select>
        </el-form-item>
        
        <el-form-item prop="description" label="描述">
          <el-input v-model="form.description" type="textarea" :rows="2" placeholder="备注说明" />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" @click="saveHost">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { hostApi } from '@/api/host'
import api from '@/api'
import { Plus, Monitor } from '@element-plus/icons-vue'

const router = useRouter()

// 列表数据
const hosts = ref([])
const groups = ref([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)
const searchText = ref('')

// 表单相关
const showAddDialog = ref(false)
const editMode = ref(false)
const editId = ref(null)
const formRef = ref()
const form = reactive({
  name: '',
  host: '',
  port: 22,
  user: '',
  auth_type: 'password',
  password: '',
  private_key: '',
  passphrase: '',
  group_id: null,
  description: ''
})
const rules = {
  name: [{ required: true, message: '请输入名称', trigger: 'blur' }],
  host: [{ required: true, message: '请输入地址', trigger: 'blur' }],
  port: [{ required: true, message: '请输入端口', trigger: 'blur' }],
  user: [{ required: true, message: '请输入用户名', trigger: 'blur' }]
}

/**
 * 加载主机列表
 */
async function loadHosts() {
  loading.value = true
  try {
    const res = await hostApi.getList({
      page: page.value,
      page_size: pageSize.value,
      search: searchText.value
    })
    hosts.value = res.data
    total.value = res.total
  } finally {
    loading.value = false
  }
}

/**
 * 加载分组列表
 */
async function loadGroups() {
  const res = await api.get('/groups')
  groups.value = res.data
}

/**
 * 打开终端
 */
function openTerminal(host) {
  router.push(`/terminal/${host.id}`)
}

/**
 * 测试连接
 */
async function testConnection(host) {
  try {
    const res = await hostApi.testConnection(host.id)
    if (res.success) {
      ElMessage.success('连接成功')
    } else {
      ElMessage.error(res.message)
    }
  } catch (error) {
    // 错误已在拦截器中处理
  }
}

/**
 * 编辑主机
 */
function editHost(host) {
  editMode.value = true
  editId.value = host.id
  Object.assign(form, {
    name: host.name,
    host: host.host,
    port: host.port,
    user: host.user,
    auth_type: host.auth_type,
    password: '',
    private_key: '',
    passphrase: '',
    group_id: host.group_id,
    description: host.description
  })
  showAddDialog.value = true
}

/**
 * 删除主机
 */
async function deleteHost(host) {
  await ElMessageBox.confirm(`确定要删除主机 "${host.name}" 吗？`, '提示', {
    type: 'warning'
  })
  
  await hostApi.delete(host.id)
  ElMessage.success('删除成功')
  loadHosts()
}

/**
 * 保存主机
 */
async function saveHost() {
  await formRef.value.validate()
  
  if (editMode.value) {
    await hostApi.update(editId.value, form)
    ElMessage.success('更新成功')
  } else {
    await hostApi.create(form)
    ElMessage.success('添加成功')
  }
  
  showAddDialog.value = false
  loadHosts()
}

/**
 * 重置表单
 */
function resetForm() {
  editMode.value = false
  editId.value = null
  Object.assign(form, {
    name: '',
    host: '',
    port: 22,
    user: '',
    auth_type: 'password',
    password: '',
    private_key: '',
    passphrase: '',
    group_id: null,
    description: ''
  })
}

onMounted(() => {
  loadHosts()
  loadGroups()
})
</script>

<style scoped>
.hosts-page {
  background: #fff;
  padding: 20px;
  border-radius: 4px;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  margin-bottom: 20px;
}

.pagination {
  margin-top: 20px;
  display: flex;
  justify-content: flex-end;
}
</style>
