<template>
  <div class="gallery-page">
    <PublicHeader
      :site-name="siteName"
      show-upload-link
      :show-admin-button="auth.isAdmin"
      :show-gallery-link="false"
      logout-redirect="/login"
    />

    <main class="main">
      <section class="gallery-shell">
        <div class="page-heading">
          <div>
            <p class="section-kicker">Library</p>
            <h2>图片库</h2>
          </div>
          <div class="page-stats">
            <span>{{ total }} 张图片</span>
            <span v-if="selectedIds.length > 0">已选 {{ selectedIds.length }} 张</span>
          </div>
        </div>

        <div class="toolbar">
          <div class="toolbar-status">
            <strong>{{ selectedIds.length > 0 ? '批量操作' : '我的图片' }}</strong>
            <span>{{ selectedIds.length > 0 ? '点击图片可继续调整选择' : '点击图片选择，使用查看按钮打开链接详情' }}</span>
          </div>
          <div v-if="selectedIds.length > 0" class="toolbar-actions">
            <el-button type="danger" @click="handleBatchDelete">
              删除选中 ({{ selectedIds.length }})
            </el-button>
            <el-button @click="selectedIds = []">取消</el-button>
          </div>
        </div>

        <div v-if="images.length === 0 && !loading" class="empty">
          <el-empty description="还没有上传图片" />
          <el-button type="primary" @click="$router.push('/')">去上传</el-button>
        </div>

        <div class="image-grid" v-else>
          <div
            v-for="img in images"
            :key="img.id"
            class="grid-item"
            :class="{ selected: selectedIds.includes(img.id) }"
            @click="toggleSelect(img.id)"
          >
            <div class="thumb">
              <img :src="img.thumbnail_url || img.direct_url" :alt="img.original_name" loading="lazy" />
              <span class="select-badge">{{ selectedIds.includes(img.id) ? '已选' : '选择' }}</span>
              <div class="item-overlay">
                <el-button type="primary" size="small" circle @click.stop="showDetail(img)">
                  <el-icon><View /></el-icon>
                </el-button>
                <el-button type="danger" size="small" circle @click.stop="handleDelete(img.id)">
                  <el-icon><Delete /></el-icon>
                </el-button>
              </div>
            </div>

            <div class="item-info">
              <strong :title="img.original_name">{{ img.original_name }}</strong>
              <div class="item-meta">
                <span>{{ formatFileSize(img.size) }}</span>
                <span>{{ formatDate(img.created_at) }}</span>
              </div>
            </div>
          </div>
        </div>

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
    </main>

    <el-dialog v-model="dialogVisible" title="图片详情" width="700px">
      <div v-if="currentImage" class="detail-preview">
        <img
          :src="currentImage.direct_url || currentImage.thumbnail_url"
          :alt="currentImage.original_name"
        />
      </div>
      <LinkGenerator v-if="currentLinks" :links="currentLinks" :name="currentImage?.original_name" />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { View, Delete } from '@element-plus/icons-vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { getImages, deleteImage, batchDeleteImages, type ImageItem, type LinkFormats } from '@/api/images'
import { useSiteConfig } from '@/composables/useSiteConfig'
import { createImageLinks } from '@/utils/imageLinks'
import { formatDate, formatFileSize } from '@/utils/format'
import PublicHeader from '@/components/PublicHeader.vue'
import LinkGenerator from '@/components/LinkGenerator.vue'

const auth = useAuthStore()
const { siteName, loadSiteConfig } = useSiteConfig()

const images = ref<ImageItem[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = 20
const loading = ref(false)
const selectedIds = ref<number[]>([])

const dialogVisible = ref(false)
const currentImage = ref<ImageItem | null>(null)
const currentLinks = ref<LinkFormats | null>(null)

onMounted(() => {
  loadSiteConfig()
  fetchImages()
})

async function fetchImages() {
  loading.value = true
  try {
    const data = await getImages(currentPage.value, pageSize)
    images.value = data.content
    total.value = data.total
  } finally {
    loading.value = false
  }
}

function toggleSelect(id: number) {
  const idx = selectedIds.value.indexOf(id)
  if (idx >= 0) {
    selectedIds.value.splice(idx, 1)
  } else {
    selectedIds.value.push(id)
  }
}

async function handleDelete(id: number) {
  try {
    await ElMessageBox.confirm('确定删除这张图片？', '确认删除', { type: 'warning' })
    await deleteImage(id)
    ElMessage.success('删除成功')
    fetchImages()
  } catch { /* cancelled */ }
}

async function handleBatchDelete() {
  try {
    await ElMessageBox.confirm(`确定删除选中的 ${selectedIds.value.length} 张图片？`, '确认删除', { type: 'warning' })
    await batchDeleteImages(selectedIds.value)
    ElMessage.success('批量删除成功')
    selectedIds.value = []
    fetchImages()
  } catch { /* cancelled */ }
}

function showDetail(img: ImageItem) {
  currentImage.value = img
  currentLinks.value = createImageLinks(img)
  dialogVisible.value = true
}
</script>

<style scoped>
.gallery-page {
  min-height: 100vh;
}

.main {
  max-width: 1200px;
  margin: 28px auto 48px;
  padding: 0 28px;
}

.gallery-shell {
  padding: 22px;
  background: var(--app-surface, #fff);
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 8px;
  box-shadow: var(--app-shadow, 0 12px 32px rgba(31, 42, 55, 0.08));
}

.page-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 18px;
}

.section-kicker {
  color: var(--app-accent, #0f766e);
  font-size: 12px;
  font-weight: 700;
  line-height: 1.4;
}

.page-heading h2 {
  margin-top: 2px;
  color: var(--app-text, #1f2a37);
  font-size: 22px;
  line-height: 1.3;
}

.page-stats {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
}

.page-stats span {
  padding: 5px 10px;
  color: var(--app-text-muted, #6b7886);
  background: var(--app-surface-muted, #f0f5f8);
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 999px;
  font-size: 12px;
}

.toolbar {
  margin-bottom: 16px;
  padding: 12px 14px;
  background: #f8fafc;
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 8px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.toolbar-status {
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.toolbar-status strong {
  color: var(--app-text, #1f2a37);
  font-size: 14px;
}

.toolbar-status span {
  color: var(--app-text-muted, #6b7886);
  font-size: 12px;
}

.toolbar-actions {
  display: flex;
  flex-shrink: 0;
  gap: 8px;
}

.empty {
  text-align: center;
  padding: 80px 0;
}

.image-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
}

.grid-item {
  background: #fff;
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: border-color 0.2s, box-shadow 0.2s, transform 0.2s;
}

.grid-item:hover {
  border-color: var(--app-border-strong, #c6d4df);
  box-shadow: 0 10px 24px rgba(31, 42, 55, 0.08);
  transform: translateY(-1px);
}

.thumb {
  position: relative;
  aspect-ratio: 4 / 3;
  background: #eef2f6;
}

.thumb img {
  width: 100%;
  height: 100%;
  object-fit: cover;
  display: block;
}

.grid-item.selected {
  border-color: var(--app-primary, #2563eb);
  box-shadow: 0 0 0 3px rgba(37, 99, 235, 0.16);
}

.select-badge {
  position: absolute;
  left: 10px;
  top: 10px;
  padding: 3px 8px;
  color: #fff;
  background: rgba(31, 42, 55, 0.74);
  border-radius: 999px;
  font-size: 12px;
  line-height: 1.4;
}

.grid-item.selected .select-badge {
  background: var(--app-primary, #2563eb);
}

.item-overlay {
  position: absolute;
  top: 8px;
  right: 8px;
  display: flex;
  gap: 4px;
  opacity: 0;
  transition: opacity 0.2s;
}

.grid-item:hover .item-overlay {
  opacity: 1;
}

.item-info {
  padding: 12px;
}

.item-info strong {
  display: block;
  overflow: hidden;
  color: var(--app-text, #1f2a37);
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.item-meta {
  display: flex;
  justify-content: space-between;
  gap: 10px;
  margin-top: 7px;
  color: var(--app-text-muted, #6b7886);
  font-size: 12px;
}

.pagination {
  margin-top: 24px;
  display: flex;
  justify-content: center;
}

.detail-preview {
  margin-bottom: 16px;
  text-align: center;
}

.detail-preview img {
  max-width: 100%;
  max-height: 400px;
  border-radius: 8px;
}

@media (max-width: 640px) {
  .main {
    padding: 0 16px;
  }

  .gallery-shell {
    padding: 16px;
  }

  .page-heading,
  .toolbar {
    align-items: flex-start;
    flex-direction: column;
  }

  .page-stats,
  .toolbar-actions {
    justify-content: flex-start;
  }
}
</style>
