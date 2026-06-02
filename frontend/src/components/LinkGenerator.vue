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
        :model-value="links[activeTab]"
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
import { ref } from 'vue'
import { ElMessage } from 'element-plus'

const props = defineProps<{
  links: Record<string, string>
  name?: string
}>()

const activeTab = ref('url')

async function copyLink() {
  try {
    await navigator.clipboard.writeText(props.links[activeTab.value])
    ElMessage.success('已复制到剪贴板')
  } catch {
    // Fallback
    const el = document.createElement('textarea')
    el.value = props.links[activeTab.value]
    document.body.appendChild(el)
    el.select()
    document.execCommand('copy')
    document.body.removeChild(el)
    ElMessage.success('已复制到剪贴板')
  }
}
</script>

<script lang="ts">
import { CopyDocument } from '@element-plus/icons-vue'
export default { components: { CopyDocument } }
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
</style>
