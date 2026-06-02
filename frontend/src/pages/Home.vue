<template>
  <div class="home-page">
    <header class="header">
      <div class="header-content">
        <h1 class="site-title" @click="$router.push('/')">{{ siteName }}</h1>
        <div class="header-actions">
          <el-button v-if="!auth.isLoggedIn" type="primary" size="small" @click="$router.push('/login')">
            登录
          </el-button>
          <el-dropdown v-else>
            <el-button type="default" size="small">
              {{ auth.user?.username }} <el-icon><ArrowDown /></el-icon>
            </el-button>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item @click="$router.push('/gallery')">我的图片</el-dropdown-item>
                <el-dropdown-item @click="goToAdmin">管理后台</el-dropdown-item>
                <el-dropdown-item divided @click="auth.logout(); $router.push('/')">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
          <el-button size="small" @click="goToAdmin">
            管理后台
          </el-button>
        </div>
      </div>
    </header>

    <main class="main">
      <UploadZone :max-size-mb="maxSizeMb" @upload="handleUpload" />

      <div v-if="uploadResults.length > 0" class="results">
        <div v-for="(result, i) in uploadResults" :key="i" class="result-item">
          <div class="result-preview">
            <img :src="result.links.direct || result.links.url" :alt="result.image.original_name" />
          </div>
          <LinkGenerator :links="result.links" :name="result.image.original_name" />
        </div>
      </div>

      <div class="tips">
        <h3>提示</h3>
        <ul>
          <li>支持拖放、点击选择、Ctrl+V 粘贴上传</li>
          <li>上传后自动生成多种格式的链接，点击复制即可使用</li>
          <li>登录用户可以管理已上传的图片</li>
        </ul>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useAuthStore } from '@/stores/auth'
import { uploadImage, type UploadResult } from '@/api/images'
import { getSiteConfig } from '@/api/public'
import UploadZone from '@/components/UploadZone.vue'
import LinkGenerator from '@/components/LinkGenerator.vue'

const auth = useAuthStore()
const router = useRouter()
const siteName = ref('OneDrive 图床')
const maxSizeMb = ref(20)

const uploadResults = ref<UploadResult[]>([])

onMounted(async () => {
  try {
    const cfg = await getSiteConfig()
    if (cfg.site_name) siteName.value = cfg.site_name
    maxSizeMb.value = Math.round(parseInt(cfg.max_file_size) / (1024 * 1024))
  } catch { /* use defaults */ }
})

function goToAdmin() {
  if (!auth.isLoggedIn) {
    router.push({ path: '/login', query: { redirect: '/admin' } })
    return
  }

  if (!auth.isAdmin) {
    ElMessage.warning('当前账号没有管理后台权限')
    return
  }

  router.push('/admin')
}

async function handleUpload(files: File[]) {
  for (const file of files) {
    try {
      const result = await uploadImage(file)
      uploadResults.value.unshift(result)
      ElMessage.success(`${file.name} 上传成功`)
    } catch (err: any) {
      ElMessage.error(`${file.name} 上传失败: ${err.message || 'Unknown error'}`)
    }
  }
}
</script>

<script lang="ts">
import { ArrowDown } from '@element-plus/icons-vue'
export default { components: { ArrowDown } }
</script>

<style scoped>
.home-page {
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  background: #fff;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.08);
  padding: 0 24px;
  height: 60px;
  display: flex;
  align-items: center;
}

.header-content {
  max-width: 800px;
  margin: 0 auto;
  width: 100%;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.site-title {
  font-size: 22px;
  font-weight: 700;
  color: #409EFF;
  cursor: pointer;
}

.header-actions {
  display: flex;
  gap: 8px;
  align-items: center;
}

.main {
  flex: 1;
  max-width: 800px;
  margin: 32px auto;
  padding: 0 24px;
  width: 100%;
}

.results {
  margin-top: 24px;
}

.result-item {
  margin-bottom: 24px;
}

.result-preview {
  text-align: center;
  margin-bottom: 8px;
}

.result-preview img {
  max-width: 100%;
  max-height: 200px;
  border-radius: 8px;
}

.tips {
  margin-top: 48px;
  padding: 24px;
  background: #fff;
  border-radius: 8px;
}

.tips h3 {
  margin-bottom: 12px;
}

.tips ul {
  padding-left: 20px;
  color: #606266;
  line-height: 2;
}
</style>
