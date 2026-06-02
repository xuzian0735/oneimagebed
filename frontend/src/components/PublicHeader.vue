<template>
  <header class="public-header">
    <div class="public-header__inner" :style="{ maxWidth: props.maxWidth }">
      <button class="brand" type="button" @click="router.push('/')">
        <span class="brand__mark">
          <el-icon><PictureRounded /></el-icon>
        </span>
        <span class="brand__text">{{ props.siteName }}</span>
      </button>

      <div class="public-header__actions">
        <el-button v-if="props.showUploadLink" @click="router.push('/')">
          <el-icon><Upload /></el-icon>
          上传
        </el-button>

        <el-button v-if="!auth.isLoggedIn" type="primary" size="small" @click="router.push('/login')">
          登录
        </el-button>

        <el-dropdown v-else>
          <el-button type="default" size="small">
            {{ auth.user?.username }}
            <el-icon><ArrowDown /></el-icon>
          </el-button>
          <template #dropdown>
            <el-dropdown-menu>
              <el-dropdown-item v-if="props.showGalleryLink" @click="router.push('/gallery')">图片库</el-dropdown-item>
              <el-dropdown-item v-if="auth.isAdmin" @click="router.push('/admin')">管理后台</el-dropdown-item>
              <el-dropdown-item divided @click="logout">退出登录</el-dropdown-item>
            </el-dropdown-menu>
          </template>
        </el-dropdown>

        <el-button v-if="props.showAdminButton" size="small" @click="goToAdmin">
          <el-icon><Setting /></el-icon>
          管理后台
        </el-button>
      </div>
    </div>
  </header>
</template>

<script setup lang="ts">
import { ArrowDown, PictureRounded, Setting, Upload } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const props = withDefaults(defineProps<{
  siteName?: string
  maxWidth?: string
  showAdminButton?: boolean
  showGalleryLink?: boolean
  showUploadLink?: boolean
  logoutRedirect?: string
}>(), {
  siteName: 'OneDrive 图床',
  maxWidth: '1200px',
  showAdminButton: true,
  showGalleryLink: true,
  showUploadLink: false,
  logoutRedirect: '/',
})

const auth = useAuthStore()
const router = useRouter()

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

function logout() {
  auth.logout()
  router.push(props.logoutRedirect)
}
</script>

<style scoped>
.public-header {
  position: sticky;
  top: 0;
  z-index: 20;
  min-height: 64px;
  padding: 0 28px;
  display: flex;
  align-items: center;
  background: rgba(255, 255, 255, 0.92);
  border-bottom: 1px solid var(--app-border);
  backdrop-filter: blur(14px);
}

.public-header__inner {
  width: 100%;
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;
}

.brand {
  min-width: 0;
  display: inline-flex;
  align-items: center;
  gap: 10px;
  color: var(--app-text);
  cursor: pointer;
  background: transparent;
  border: 0;
  text-align: left;
}

.brand__mark {
  width: 34px;
  height: 34px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  color: #fff;
  background: linear-gradient(135deg, var(--app-primary), var(--app-accent));
  border-radius: 8px;
}

.brand__text {
  min-width: 0;
  overflow: hidden;
  font-size: 19px;
  font-weight: 700;
  line-height: 1.2;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.public-header__actions {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
  justify-content: flex-end;
}

@media (max-width: 520px) {
  .public-header {
    height: auto;
    min-height: 60px;
    padding: 12px 16px;
  }

  .public-header__inner {
    align-items: flex-start;
    flex-direction: column;
  }

  .public-header__actions {
    justify-content: flex-start;
  }
}
</style>
