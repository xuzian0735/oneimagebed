<template>
  <div
    class="upload-zone"
    :class="{ 'is-dragover': isDragOver }"
    @dragover.prevent="isDragOver = true"
    @dragleave.prevent="isDragOver = false"
    @drop.prevent="handleDrop"
    @paste="handlePaste"
  >
    <div class="upload-content">
      <el-icon :size="64" color="#409EFF"><UploadFilled /></el-icon>
      <p class="upload-text">拖放图片到此处，或点击选择</p>
      <p class="upload-hint">支持 JPG、PNG、GIF、WebP、BMP、SVG，最大 {{ maxSizeMb }}MB</p>
      <p class="upload-hint">也可以直接 Ctrl+V 粘贴图片</p>
      <input
        ref="fileInput"
        type="file"
        accept="image/*"
        multiple
        style="display: none"
        @change="handleFileSelect"
      />
      <el-button type="primary" size="large" @click="openFileDialog" style="margin-top: 16px">
        选择图片
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { ElMessage } from 'element-plus'

defineProps<{
  maxSizeMb?: number
}>()

const emit = defineEmits<{
  (e: 'upload', files: File[]): void
}>()

const isDragOver = ref(false)
const fileInput = ref<HTMLInputElement>()

function openFileDialog() {
  fileInput.value?.click()
}

function handleFileSelect(event: Event) {
  const input = event.target as HTMLInputElement
  if (input.files) {
    emit('upload', Array.from(input.files))
    input.value = ''
  }
}

function handleDrop(event: DragEvent) {
  isDragOver.value = false
  const files = event.dataTransfer?.files
  if (files && files.length > 0) {
    const imageFiles = Array.from(files).filter((f) => f.type.startsWith('image/'))
    if (imageFiles.length === 0) {
      ElMessage.warning('请上传图片文件')
      return
    }
    emit('upload', imageFiles)
  }
}

function handlePaste(event: ClipboardEvent) {
  const items = event.clipboardData?.items
  if (!items) return

  const files: File[] = []
  for (const item of items) {
    if (item.type.startsWith('image/')) {
      const file = item.getAsFile()
      if (file) files.push(file)
    }
  }
  if (files.length > 0) {
    emit('upload', files)
  }
}
</script>

<script lang="ts">
import { UploadFilled } from '@element-plus/icons-vue'
export default { components: { UploadFilled } }
</script>

<style scoped>
.upload-zone {
  border: 2px dashed #dcdfe6;
  border-radius: 12px;
  padding: 48px 24px;
  text-align: center;
  transition: all 0.3s;
  background: #fff;
  cursor: pointer;
}

.upload-zone:hover,
.upload-zone.is-dragover {
  border-color: #409EFF;
  background: #ecf5ff;
}

.upload-text {
  font-size: 18px;
  color: #606266;
  margin-top: 16px;
}

.upload-hint {
  font-size: 13px;
  color: #909399;
  margin-top: 8px;
}
</style>
