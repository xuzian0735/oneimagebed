<template>
  <div class="admin-layout">
    <el-container>
      <el-aside width="232px">
        <div class="aside-header">
          <div class="aside-logo">
            <el-icon><PictureFilled /></el-icon>
          </div>
          <div>
            <h2>管理后台</h2>
            <p>OneDrive 图床</p>
          </div>
        </div>
        <el-menu
          :default-active="activeMenu"
          router
          background-color="#111827"
          text-color="#cbd5e1"
          active-text-color="#ffffff"
        >
          <el-menu-item index="/admin/dashboard">
            <el-icon><DataAnalysis /></el-icon>
            <span>仪表盘</span>
          </el-menu-item>
          <el-menu-item index="/admin/images">
            <el-icon><PictureFilled /></el-icon>
            <span>图片管理</span>
          </el-menu-item>
          <el-menu-item index="/admin/users">
            <el-icon><UserFilled /></el-icon>
            <span>用户管理</span>
          </el-menu-item>
          <el-menu-item index="/admin/settings">
            <el-icon><Setting /></el-icon>
            <span>系统设置</span>
          </el-menu-item>
        </el-menu>
        <div class="aside-footer">
          <el-button text class="front-link" @click="$router.push('/')">
            <el-icon><ArrowLeft /></el-icon> 返回前台
          </el-button>
        </div>
      </el-aside>
      <el-main>
        <router-view />
      </el-main>
    </el-container>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import { DataAnalysis, PictureFilled, UserFilled, Setting, ArrowLeft } from '@element-plus/icons-vue'

const route = useRoute()
const activeMenu = computed(() => route.path)
</script>

<style scoped>
.admin-layout {
  min-height: 100vh;
}

.el-aside {
  background-color: #111827;
  min-height: 100vh;
  position: relative;
  border-right: 1px solid rgba(255, 255, 255, 0.08);
}

.aside-header {
  min-height: 76px;
  padding: 18px 16px;
  display: flex;
  align-items: center;
  gap: 12px;
  color: #fff;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.aside-logo {
  width: 38px;
  height: 38px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  background: linear-gradient(135deg, var(--app-primary), var(--app-accent));
  border-radius: 8px;
}

.aside-header h2 {
  font-size: 18px;
  font-weight: 600;
  line-height: 1.2;
}

.aside-header p {
  margin-top: 4px;
  color: #94a3b8;
  font-size: 12px;
  line-height: 1.3;
}

:deep(.el-menu) {
  border-right: 0;
  padding: 10px;
}

:deep(.el-menu-item) {
  height: 42px;
  margin-bottom: 4px;
  border-radius: 8px;
}

:deep(.el-menu-item.is-active) {
  background: rgba(37, 99, 235, 0.95);
}

.aside-footer {
  position: absolute;
  bottom: 16px;
  left: 16px;
}

.front-link {
  color: #bfcbd9;
}

.el-main {
  background: var(--app-bg);
  min-height: 100vh;
  padding: 28px;
}
</style>
