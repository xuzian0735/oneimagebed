<template>
  <div
    class="upload-zone"
    :class="{ 'is-dragover': isDragOver }"
    role="button"
    tabindex="0"
    @click="openFileDialog"
    @keydown.enter.space.prevent="openFileDialog"
    @dragover.prevent="isDragOver = true"
    @dragleave.prevent="isDragOver = false"
    @drop.prevent="handleDrop"
    @paste="handlePaste"
  >
    <div class="upload-content">
      <div class="upload-icon">
        <el-icon :size="36"><UploadFilled /></el-icon>
      </div>
      <div class="upload-copy">
        <p class="upload-text">拖放图片到此处</p>
        <p class="upload-hint">JPG、PNG、GIF、WebP、BMP、SVG · 最大 {{ maxSizeMb }}MB</p>
      </div>
      <input
        ref="fileInput"
        type="file"
        accept="image/*"
        multiple
        class="file-input"
        @change="handleFileSelect"
      />
      <el-button type="primary" size="large" class="upload-button" @click.stop="openFileDialog">
        选择图片
      </el-button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import { UploadFilled } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

withDefaults(defineProps<{
  maxSizeMb?: number
}>(), {
  maxSizeMb: 20,
})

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

<style scoped>
.upload-zone {
  position: relative;
  min-height: 286px;
  display: flex;
  align-items: center;
  justify-content: center;
  border: 1px dashed var(--app-border-strong, #c6d4df);
  border-radius: 8px;
  padding: 38px 28px;
  text-align: center;
  transition: border-color 0.2s, background-color 0.2s, box-shadow 0.2s;
  background: linear-gradient(180deg, #ffffff, #f8fbfd);
  cursor: pointer;
}

.upload-zone:hover,
.upload-zone.is-dragover {
  border-color: var(--app-primary, #2563eb);
  background: #f4f8ff;
  box-shadow: var(--app-shadow, 0 12px 32px rgba(31, 42, 55, 0.08));
}

.upload-content {
  max-width: 420px;
  display: flex;
  align-items: center;
  flex-direction: column;
}

.upload-icon {
  width: 72px;
  height: 72px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  color: var(--app-primary, #2563eb);
  background: #edf5ff;
  border: 1px solid #d7e8ff;
  border-radius: 8px;
}

.upload-copy {
  margin-top: 18px;
}

.upload-text {
  color: var(--app-text, #303133);
  font-size: 20px;
  font-weight: 700;
  line-height: 1.4;
}

.upload-hint {
  font-size: 13px;
  color: var(--app-text-muted, #909399);
  margin-top: 8px;
}

.file-input {
  display: none;
}

.upload-button {
  margin-top: 22px;
}

@media (max-width: 560px) {
  .upload-zone {
    min-height: 240px;
    padding: 30px 18px;
  }
}
</style>
