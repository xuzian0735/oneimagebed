<template>
  <div class="home-page">
    <PublicHeader :site-name="siteName" max-width="1120px" />

    <main class="main">
      <section class="upload-panel">
        <div class="panel-heading">
          <div>
            <p class="section-kicker">Image Hosting</p>
            <h2>上传图片</h2>
          </div>
          <div class="upload-badges">
            <span>最大 {{ maxSizeMb }}MB</span>
            <span>多图上传</span>
            <span>粘贴上传</span>
          </div>
        </div>

        <UploadZone :max-size-mb="maxSizeMb" @upload="handleUpload" />
      </section>

      <section v-if="uploadTasks.length > 0" class="upload-tasks">
        <div class="upload-tasks__header">
          <div>
            <h3>上传队列</h3>
            <p>{{ uploadingCount > 0 ? `${uploadingCount} 个文件正在上传` : '本次上传已处理完成' }}</p>
          </div>
          <el-button text size="small" @click="clearFinishedTasks">清除已完成</el-button>
        </div>

        <div class="task-list">
          <div v-for="task in uploadTasks" :key="task.id" class="task-item">
            <div class="task-meta">
              <div class="task-name" :title="task.name">{{ task.name }}</div>
              <div class="task-subtitle">
                <span>{{ formatFileSize(task.size) }}</span>
                <span>{{ taskLabel(task.status) }}</span>
              </div>
            </div>
            <el-progress
              class="task-progress"
              :percentage="task.progress"
              :status="progressStatus(task.status)"
              :stroke-width="8"
            />
            <div v-if="task.error" class="task-error">{{ task.error }}</div>
          </div>
        </div>
      </section>

      <section v-if="uploadResults.length > 0" class="results">
        <div class="section-heading">
          <div>
            <p class="section-kicker">Links</p>
            <h3>本次生成</h3>
          </div>
          <span>{{ uploadResults.length }} 张</span>
        </div>

        <div v-for="(result, i) in uploadResults" :key="i" class="result-item">
          <div class="result-preview">
            <img :src="result.links.direct || result.links.url" :alt="result.image.original_name" />
            <div class="result-info">
              <strong :title="result.image.original_name">{{ result.image.original_name }}</strong>
              <span>{{ formatFileSize(result.image.size) }}</span>
            </div>
          </div>
          <LinkGenerator :links="result.links" :name="result.image.original_name" />
        </div>
      </section>
    </main>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { uploadImage, type UploadResult } from '@/api/images'
import { useSiteConfig } from '@/composables/useSiteConfig'
import { formatFileSize } from '@/utils/format'
import PublicHeader from '@/components/PublicHeader.vue'
import UploadZone from '@/components/UploadZone.vue'
import LinkGenerator from '@/components/LinkGenerator.vue'

type UploadTaskStatus = 'pending' | 'uploading' | 'success' | 'error'

interface UploadTask {
  id: number
  name: string
  size: number
  progress: number
  status: UploadTaskStatus
  error?: string
}

const uploadResults = ref<UploadResult[]>([])
const uploadTasks = ref<UploadTask[]>([])
const { siteName, maxSizeMb, loadSiteConfig } = useSiteConfig()
let taskId = 0

const uploadingCount = computed(() => (
  uploadTasks.value.filter((task) => task.status === 'pending' || task.status === 'uploading').length
))

onMounted(loadSiteConfig)

async function handleUpload(files: File[]) {
  const jobs = files.map((file) => {
    const task: UploadTask = {
      id: ++taskId,
      name: file.name,
      size: file.size,
      progress: 0,
      status: 'pending',
    }

    uploadTasks.value.unshift(task)

    return { file, task }
  })

  for (const { file, task } of jobs) {
    try {
      task.status = 'uploading'
      const result = await uploadImage(file, (pct) => {
        task.progress = Math.min(Math.max(pct, task.progress), 99)
      })
      task.progress = 100
      task.status = 'success'
      uploadResults.value.unshift(result)
      ElMessage.success(`${file.name} 上传成功`)
    } catch (err: any) {
      task.status = 'error'
      task.error = err.message || 'Unknown error'
      ElMessage.error(`${file.name} 上传失败: ${err.message || 'Unknown error'}`)
    }
  }
}

function taskLabel(status: UploadTaskStatus): string {
  const labels: Record<UploadTaskStatus, string> = {
    pending: '等待中',
    uploading: '上传中',
    success: '上传完成',
    error: '上传失败',
  }
  return labels[status]
}

function progressStatus(status: UploadTaskStatus): 'success' | 'exception' | undefined {
  if (status === 'success') return 'success'
  if (status === 'error') return 'exception'
  return undefined
}

function clearFinishedTasks() {
  uploadTasks.value = uploadTasks.value.filter((task) => task.status === 'pending' || task.status === 'uploading')
}
</script>

<style scoped>
.home-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.main {
  flex: 1;
  max-width: 1120px;
  margin: 28px auto 48px;
  padding: 0 28px;
  width: 100%;
}

.upload-panel {
  padding: 22px;
  background: var(--app-surface, #fff);
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 8px;
  box-shadow: var(--app-shadow, 0 12px 32px rgba(31, 42, 55, 0.08));
}

.panel-heading,
.section-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 18px;
}

.section-heading {
  margin-bottom: 14px;
}

.section-kicker {
  color: var(--app-accent, #0f766e);
  font-size: 12px;
  font-weight: 700;
  letter-spacing: 0;
  line-height: 1.4;
}

.panel-heading h2,
.section-heading h3 {
  margin-top: 2px;
  color: var(--app-text, #1f2a37);
  font-size: 22px;
  line-height: 1.3;
}

.section-heading span {
  color: var(--app-text-muted, #6b7886);
  font-size: 13px;
}

.upload-badges {
  display: flex;
  flex-wrap: wrap;
  justify-content: flex-end;
  gap: 8px;
}

.upload-badges span {
  padding: 5px 10px;
  color: var(--app-text-muted, #6b7886);
  background: var(--app-surface-muted, #f0f5f8);
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 999px;
  font-size: 12px;
}

.results {
  margin-top: 24px;
}

.upload-tasks {
  margin-top: 20px;
  padding: 18px;
  background: var(--app-surface, #fff);
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 8px;
}

.upload-tasks__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 14px;
}

.upload-tasks__header h3 {
  color: var(--app-text, #303133);
  font-size: 16px;
  line-height: 1.4;
}

.upload-tasks__header p {
  margin-top: 2px;
  color: var(--app-text-muted, #606266);
  font-size: 13px;
}

.task-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.task-item {
  padding: 12px;
  background: #f8fafc;
  border: 1px solid var(--app-border, #ebeef5);
  border-radius: 8px;
}

.task-meta {
  display: flex;
  justify-content: space-between;
  gap: 12px;
  margin-bottom: 8px;
}

.task-name {
  min-width: 0;
  color: var(--app-text, #303133);
  font-size: 14px;
  font-weight: 600;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.task-subtitle {
  display: flex;
  flex-shrink: 0;
  gap: 10px;
  color: var(--app-text-muted, #909399);
  font-size: 12px;
}

.task-progress {
  width: 100%;
}

.task-error {
  margin-top: 8px;
  color: #dc2626;
  font-size: 12px;
  line-height: 1.5;
}

.result-item {
  display: grid;
  grid-template-columns: minmax(220px, 300px) minmax(0, 1fr);
  gap: 16px;
  margin-bottom: 18px;
  align-items: start;
}

.result-preview {
  overflow: hidden;
  background: var(--app-surface, #fff);
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 8px;
}

.result-preview img {
  width: 100%;
  height: 190px;
  display: block;
  object-fit: cover;
}

.result-info {
  padding: 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.result-info strong {
  min-width: 0;
  overflow: hidden;
  color: var(--app-text, #1f2a37);
  font-size: 14px;
  font-weight: 600;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.result-info span {
  flex-shrink: 0;
  color: var(--app-text-muted, #6b7886);
  font-size: 12px;
}

@media (max-width: 560px) {
  .main {
    padding: 0 16px;
  }

  .upload-panel {
    padding: 16px;
  }

  .panel-heading,
  .section-heading {
    align-items: flex-start;
    flex-direction: column;
  }

  .upload-badges {
    justify-content: flex-start;
  }

  .upload-tasks__header,
  .task-meta {
    align-items: flex-start;
    flex-direction: column;
  }

  .task-subtitle {
    flex-wrap: wrap;
  }

  .result-item {
    grid-template-columns: 1fr;
  }
}
</style>
