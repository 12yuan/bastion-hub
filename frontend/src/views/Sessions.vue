<template>
  <div class="sessions-page">
    <el-table :data="sessions" v-loading="loading" stripe>
      <el-table-column prop="user" label="用户" width="120">
        <template #default="{ row }">
          {{ row.user?.username || '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="host" label="主机" min-width="150">
        <template #default="{ row }">
          {{ row.host?.name || '-' }} ({{ row.host?.host }})
        </template>
      </el-table-column>
      <el-table-column prop="start_time" label="开始时间" width="180">
        <template #default="{ row }">
          {{ formatDate(row.start_time) }}
        </template>
      </el-table-column>
      <el-table-column prop="end_time" label="结束时间" width="180">
        <template #default="{ row }">
          {{ row.end_time ? formatDate(row.end_time) : '-' }}
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="getStatusType(row.status)" size="small">
            {{ getStatusText(row.status) }}
          </el-tag>
        </template>
      </el-table-column>
    </el-table>
    
    <div class="pagination">
      <el-pagination
        v-model:current-page="page"
        v-model:page-size="pageSize"
        :total="total"
        :page-sizes="[10, 20, 50]"
        layout="total, sizes, prev, pager, next"
        @size-change="loadSessions"
        @current-change="loadSessions"
      />
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/api'

const sessions = ref([])
const loading = ref(false)
const total = ref(0)
const page = ref(1)
const pageSize = ref(20)

async function loadSessions() {
  loading.value = true
  try {
    const res = await api.get('/sessions', {
      params: { page: page.value, page_size: pageSize.value }
    })
    sessions.value = res.data
    total.value = res.total
  } finally {
    loading.value = false
  }
}

function formatDate(dateStr) {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleString('zh-CN')
}

function getStatusType(status) {
  const map = { active: 'success', closed: 'info', error: 'danger' }
  return map[status] || 'info'
}

function getStatusText(status) {
  const map = { active: '进行中', closed: '已关闭', error: '错误' }
  return map[status] || status
}

onMounted(() => loadSessions())
</script>

<style scoped>
.sessions-page { background: #fff; padding: 20px; border-radius: 4px; }
.pagination { margin-top: 20px; display: flex; justify-content: flex-end; }
</style>
