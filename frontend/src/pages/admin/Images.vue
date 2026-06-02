<template>
  <div class="admin-images">
    <div class="page-header">
      <div>
        <p class="section-kicker">Assets</p>
        <h2>图片管理</h2>
      </div>
      <span>{{ total }} 张图片</span>
    </div>

    <section class="admin-panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="搜索文件名..." class="keyword-input" clearable @clear="search" @keyup.enter="search" />
        <el-button type="primary" @click="search">
          <el-icon><Search /></el-icon>
          搜索
        </el-button>
      </div>

      <el-table :data="images" stripe class="image-table" v-loading="loading">
        <el-table-column label="预览" width="80">
          <template #default="{ row }">
            <img :src="row.thumbnail_url || row.direct_url" :alt="row.original_name" class="image-thumb" />
          </template>
        </el-table-column>
        <el-table-column prop="original_name" label="文件名" min-width="200" show-overflow-tooltip />
        <el-table-column prop="mime_type" label="类型" width="100" />
        <el-table-column label="大小" width="100">
          <template #default="{ row }">{{ formatFileSize(row.size) }}</template>
        </el-table-column>
        <el-table-column prop="user_id" label="用户ID" width="80" />
        <el-table-column label="上传时间" width="170">
          <template #default="{ row }">{{ formatDateTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="190" fixed="right">
          <template #default="{ row }">
            <el-button size="small" @click="copyLink(row)">
              <el-icon><LinkIcon /></el-icon>
              复制
            </el-button>
            <el-button size="small" type="danger" @click="handleDelete(row.id)">
              <el-icon><DeleteIcon /></el-icon>
              删除
            </el-button>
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
    </section>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { Delete as DeleteIcon, Link as LinkIcon, Search } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import type { ImageItem } from '@/api/images'
import { getAllImages, deleteAnyImage } from '@/api/admin'
import { copyText } from '@/utils/clipboard'
import { formatDateTime, formatFileSize } from '@/utils/format'
import { getPublicImageUrl } from '@/utils/imageLinks'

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
  const url = getPublicImageUrl(row)
  try {
    await copyText(url)
    ElMessage.success('链接已复制')
  } catch {
    ElMessage.info(url)
  }
}
</script>

<style scoped>
.page-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 20px;
}

.section-kicker {
  color: var(--app-accent, #0f766e);
  font-size: 12px;
  font-weight: 700;
  line-height: 1.4;
}

.page-header h2 {
  margin-top: 2px;
  color: var(--app-text, #1f2a37);
  font-size: 24px;
  line-height: 1.3;
}

.page-header span {
  color: var(--app-text-muted, #6b7886);
  font-size: 13px;
}

.admin-panel {
  padding: 18px;
  background: #fff;
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 8px;
  box-shadow: 0 8px 20px rgba(31, 42, 55, 0.05);
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.keyword-input {
  width: 240px;
}

.image-table {
  width: 100%;
  margin-top: 16px;
}

.image-thumb {
  width: 48px;
  height: 48px;
  object-fit: cover;
  border-radius: 4px;
}

.pagination {
  margin-top: 16px;
  display: flex;
  justify-content: center;
}
</style>
