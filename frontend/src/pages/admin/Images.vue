<template>
  <div class="admin-images">
    <h3>图片管理</h3>

    <div class="filters">
      <el-input v-model="keyword" placeholder="搜索文件名..." style="width: 240px" clearable @clear="search" @keyup.enter="search" />
      <el-button type="primary" @click="search">搜索</el-button>
    </div>

    <el-table :data="images" stripe style="width: 100%; margin-top: 16px;" v-loading="loading">
      <el-table-column label="预览" width="80">
        <template #default="{ row }">
          <img :src="row.thumbnail_url || row.direct_url" style="width: 48px; height: 48px; object-fit: cover; border-radius: 4px;" />
        </template>
      </el-table-column>
      <el-table-column prop="original_name" label="文件名" min-width="200" show-overflow-tooltip />
      <el-table-column prop="mime_type" label="类型" width="100" />
      <el-table-column label="大小" width="100">
        <template #default="{ row }">{{ formatSize(row.size) }}</template>
      </el-table-column>
      <el-table-column prop="user_id" label="用户ID" width="80" />
      <el-table-column label="上传时间" width="170">
        <template #default="{ row }">{{ new Date(row.created_at).toLocaleString('zh-CN') }}</template>
      </el-table-column>
      <el-table-column label="操作" width="160" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="copyLink(row)">复制链接</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div class="pagination" v-if="total > pageSize">
      <el-pagination
        v-model:current-page="currentPage"
        :page-size="pageSize"
        :total="total"
        layout="prev, pager, next"
        @current-change="fetchImages"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { ImageItem } from '@/api/images'
import { getAllImages, deleteAnyImage } from '@/api/admin'

const images = ref<ImageItem[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = 20
const loading = ref(false)
const keyword = ref('')

onMounted(() => fetchImages())

async function fetchImages() {
  loading.value = true
  try {
    const data = await getAllImages({
      page: currentPage.value,
      per_page: pageSize,
      keyword: keyword.value,
    })
    images.value = data.content
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function search() {
  currentPage.value = 1
  fetchImages()
}

async function handleDelete(id: number) {
  try {
    await ElMessageBox.confirm('确定删除这张图片？', '确认删除', { type: 'warning' })
    await deleteAnyImage(id)
    ElMessage.success('删除成功')
    fetchImages()
  } catch { /* cancelled */ }
}

async function copyLink(row: ImageItem) {
  const url = `${window.location.origin}/api/public/image/${row.id}/${row.filename}`
  try {
    await navigator.clipboard.writeText(url)
    ElMessage.success('链接已复制')
  } catch {
    ElMessage.info(url)
  }
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
}
</script>

<style scoped>
.admin-images h3 {
  margin-bottom: 16px;
  font-size: 20px;
}

.filters {
  display: flex;
  gap: 8px;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: center;
}
</style>
