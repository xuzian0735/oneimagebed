<template>
  <div class="gallery-page">
    <header class="header">
      <div class="header-content">
        <h1 @click="$router.push('/')" style="cursor: pointer; color: #409EFF;">OneDrive 图床</h1>
        <div style="display: flex; gap: 8px; align-items: center;">
          <el-button @click="$router.push('/')">上传</el-button>
          <el-button v-if="auth.isAdmin" @click="$router.push('/admin')">管理后台</el-button>
          <el-dropdown>
            <el-button type="default">{{ auth.user?.username }} <el-icon><ArrowDown /></el-icon></el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item v-if="auth.isAdmin" @click="$router.push('/admin')">管理后台</el-dropdown-item>
                <el-dropdown-item divided @click="auth.logout(); $router.push('/login')">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </div>
    </header>

    <main class="main">
      <div class="toolbar" v-if="selectedIds.length > 0">
        <el-button type="danger" @click="handleBatchDelete">
          删除选中 ({{ selectedIds.length }})
        </el-button>
        <el-button @click="selectedIds = []">取消</el-button>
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
          <img :src="img.thumbnail_url || img.direct_url" :alt="img.original_name" loading="lazy" />
          <div class="item-overlay">
            <el-button type="primary" size="small" circle @click.stop="showDetail(img)">
              <el-icon><View /></el-icon>
            </el-button>
            <el-button type="danger" size="small" circle @click.stop="handleDelete(img.id)">
              <el-icon><Delete /></el-icon>
            </el-button>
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
    </main>

    <!-- Detail dialog -->
    <el-dialog v-model="dialogVisible" title="图片详情" width="700px">
      <div style="text-align: center; margin-bottom: 16px;" v-if="currentImage">
        <img
          :src="currentImage.direct_url || currentImage.thumbnail_url"
          style="max-width: 100%; max-height: 400px; border-radius: 8px;"
        />
      </div>
      <LinkGenerator v-if="currentLinks" :links="currentLinks" :name="currentImage?.original_name" />
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { getImages, deleteImage, batchDeleteImages, type ImageItem, type LinkFormats } from '@/api/images'
import LinkGenerator from '@/components/LinkGenerator.vue'

const auth = useAuthStore()

const images = ref<ImageItem[]>([])
const total = ref(0)
const currentPage = ref(1)
const pageSize = 20
const loading = ref(false)
const selectedIds = ref<number[]>([])

const dialogVisible = ref(false)
const currentImage = ref<ImageItem | null>(null)
const currentLinks = ref<LinkFormats | null>(null)

onMounted(() => fetchImages())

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
  currentLinks.value = {
    url: `${window.location.origin}/api/public/image/${img.id}/${img.filename}`,
    markdown: `![${img.original_name}](${window.location.origin}/api/public/image/${img.id}/${img.filename})`,
    bbcode: `[img]${window.location.origin}/api/public/image/${img.id}/${img.filename}[/img]`,
    html: `<img src="${window.location.origin}/api/public/image/${img.id}/${img.filename}" alt="${img.original_name}" />`,
    direct: img.direct_url,
  }
  dialogVisible.value = true
}
</script>

<script lang="ts">
import { ArrowDown, View, Delete } from '@element-plus/icons-vue'
export default { components: { ArrowDown, View, Delete } }
</script>

<style scoped>
.gallery-page {
  min-height: 100vh;
}

.header {
  background: #fff;
  box-shadow: 0 1px 4px rgba(0,0,0,0.08);
  padding: 0 24px;
  height: 60px;
  display: flex;
  align-items: center;
}

.header-content {
  max-width: 1200px;
  margin: 0 auto;
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.main {
  max-width: 1200px;
  margin: 24px auto;
  padding: 0 24px;
}

.toolbar {
  margin-bottom: 16px;
  padding: 12px;
  background: #fff;
  border-radius: 8px;
  display: flex;
  gap: 8px;
}

.empty {
  text-align: center;
  padding: 80px 0;
}

.image-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}

.grid-item {
  position: relative;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  aspect-ratio: 4/3;
  background: #f0f0f0;
}

.grid-item img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.grid-item.selected {
  outline: 3px solid #409EFF;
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

.pagination {
  margin-top: 24px;
  display: flex;
  justify-content: center;
}
</style>
