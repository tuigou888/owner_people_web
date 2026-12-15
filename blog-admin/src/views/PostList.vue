<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '../api'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const posts = ref<any[]>([])
const total = ref(0)
const query = reactive({ page: 1, page_size: 10, q: '' })

async function load() {
  const res: any = await api.get('/api/v1/admin/posts', { params: query })
  posts.value = res.data ?? []
  total.value = res.total ?? 0
}

async function remove(row: any) {
  try {
    await ElMessageBox.confirm(`确认删除「${row.title}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  await api.delete(`/api/v1/admin/posts/${row.id}`)
  ElMessage.success('已删除')
  load()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <header class="bar">
      <h2>文章管理</h2>
      <div>
        <el-input
          v-model="query.q"
          placeholder="按标题搜索"
          clearable
          style="width: 220px; margin-right: 8px"
          @keyup.enter="load"
        />
        <el-button @click="load">搜索</el-button>
        <router-link to="/dashboard" style="margin-right: 8px">
          <el-button>数据看板</el-button>
        </router-link>
        <router-link to="/comments" style="margin-right: 8px">
          <el-button>评论管理</el-button>
        </router-link>
        <router-link to="/posts/new">
          <el-button type="primary">写文章</el-button>
        </router-link>
        <el-button @click="auth.logout()">退出</el-button>
      </div>
    </header>

    <el-table :data="posts" stripe>
      <el-table-column prop="id" label="ID" width="70" />
      <el-table-column label="标题" min-width="220">
        <template #default="{ row }">
          <router-link :to="`/posts/${row.id}/edit`">{{ row.title }}</router-link>
        </template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'info'">
            {{ row.status === 1 ? '已发布' : '草稿' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="views" label="阅读" width="90" />
      <el-table-column label="发布时间" width="130">
        <template #default="{ row }">
          {{ (row.published_at || row.created_at || '').slice(0, 10) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="90">
        <template #default="{ row }">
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
