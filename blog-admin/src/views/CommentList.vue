<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'

const comments = ref<any[]>([])
const total = ref(0)
const query = reactive({ page: 1, page_size: 10, status: '-1' })

async function load() {
  const res: any = await api.get('/api/v1/admin/comments', { params: query })
  comments.value = res.data ?? []
  total.value = res.total ?? 0
}

function switchTab() {
  query.page = 1
  load()
}

async function review(row: any, status: number) {
  await api.put(`/api/v1/admin/comments/${row.id}/status`, { status })
  ElMessage.success(status === 1 ? '已通过' : '已拒绝')
  load()
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm('确认删除该评论？', '删除确认', { type: 'warning' })
  } catch {
    return
  }
  await api.delete(`/api/v1/admin/comments/${row.id}`)
  ElMessage.success('已删除')
  load()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <header class="bar">
      <h2>评论管理</h2>
      <router-link to="/posts">
        <el-button>文章管理</el-button>
      </router-link>
    </header>

    <el-tabs v-model="query.status" @tab-change="switchTab">
      <el-tab-pane label="全部" name="-1" />
      <el-tab-pane label="待审核" name="0" />
      <el-tab-pane label="已通过" name="1" />
      <el-tab-pane label="已拒绝" name="2" />
    </el-tabs>

    <el-table :data="comments" stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column prop="author_name" label="作者" width="120" />
      <el-table-column prop="content" label="内容" min-width="260" show-overflow-tooltip />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : row.status === 2 ? 'danger' : 'warning'">
            {{ ['待审核', '已通过', '已拒绝'][row.status] }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="时间" width="150">
        <template #default="{ row }">
          {{ (row.created_at || '').slice(0, 16).replace('T', ' ') }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="210">
        <template #default="{ row }">
          <el-button size="small" type="success" plain @click="review(row, 1)">通过</el-button>
          <el-button size="small" type="warning" plain @click="review(row, 2)">拒绝</el-button>
          <el-button size="small" type="danger" plain @click="remove(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-model:current-page="query.page"
      :page-size="query.page_size"
      :total="total"
      layout="prev, pager, next, total"
      @current-change="load"
    />
  </div>
</template>

<style scoped>
.page {
  max-width: 960px;
  margin: 0 auto;
  padding: 24px;
}
.bar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.bar h2 {
  margin: 0;
}
</style>
