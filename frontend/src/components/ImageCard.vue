<template>
  <div class="image-card" @click="$emit('click')">
    <div class="image-thumb">
      <img
        :src="getPublicImageUrl(image)"
        :alt="image.original_name"
        loading="lazy"
      />
      <div class="image-overlay" v-if="showActions">
        <el-button type="danger" size="small" circle @click.stop="$emit('delete', image.id)">
          <el-icon><Delete /></el-icon>
        </el-button>
      </div>
    </div>
    <div class="image-info">
      <div class="image-name" :title="image.original_name">{{ image.original_name }}</div>
      <div class="image-meta">
        <span>{{ formatFileSize(image.size) }}</span>
        <span>{{ formatDate(image.created_at) }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { Delete } from '@element-plus/icons-vue'
import type { ImageItem } from '@/api/images'
import { formatDate, formatFileSize } from '@/utils/format'
import { getPublicImageUrl } from '@/utils/imageLinks'

defineProps<{
  image: ImageItem
  showActions?: boolean
}>()

defineEmits<{
  (e: 'click'): void
  (e: 'delete', id: number): void
}>()
</script>

<style scoped>
.image-card {
  background: #fff;
  border-radius: 8px;
  overflow: hidden;
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
}

.image-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.image-thumb {
  position: relative;
  width: 100%;
  padding-top: 75%;
  overflow: hidden;
  background: #f0f0f0;
}

.image-thumb img {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.image-overlay {
  position: absolute;
  top: 8px;
  right: 8px;
  opacity: 0;
  transition: opacity 0.2s;
}

.image-card:hover .image-overlay {
  opacity: 1;
}

.image-info {
  padding: 10px 12px;
}

.image-name {
  font-size: 14px;
  font-weight: 500;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.image-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style>
