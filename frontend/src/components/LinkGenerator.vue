<template>
  <div class="link-generator">
    <el-tabs v-model="activeTab">
      <el-tab-pane label="URL" name="url" />
      <el-tab-pane label="Markdown" name="markdown" />
      <el-tab-pane label="BBCode" name="bbcode" />
      <el-tab-pane label="HTML" name="html" />
    </el-tabs>
    <div class="link-row">
      <el-input
        :model-value="activeValue"
        readonly
        size="large"
        class="link-input"
      />
      <el-button type="primary" size="large" @click="copyLink">
        <el-icon><CopyDocument /></el-icon>
        复制
      </el-button>
    </div>
    <div class="preview" v-if="activeTab === 'markdown' || activeTab === 'html'">
      <img :src="links.direct || links.url" :alt="name" class="preview-img" />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { CopyDocument } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import type { LinkFormats } from '@/api/images'
import { copyText } from '@/utils/clipboard'

const props = defineProps<{
  links: LinkFormats
  name?: string
}>()

type LinkTab = keyof Omit<LinkFormats, 'direct'>

const activeTab = ref<LinkTab>('url')
const activeValue = computed(() => props.links[activeTab.value] || '')

async function copyLink() {
  try {
    await copyText(activeValue.value)
    ElMessage.success('已复制到剪贴板')
  } catch {
    ElMessage.error('复制失败，请手动复制')
  }
}
</script>

<style scoped>
.link-generator {
  background: #fff;
  border-radius: 8px;
  padding: 16px;
  margin-top: 16px;
}

.link-row {
  display: flex;
  gap: 8px;
}

.link-input {
  flex: 1;
}

.preview {
  margin-top: 12px;
  text-align: center;
}

.preview-img {
  max-width: 100%;
  max-height: 300px;
  border-radius: 4px;
}

@media (max-width: 520px) {
  .link-row {
    align-items: stretch;
    flex-direction: column;
  }
}
</style>
