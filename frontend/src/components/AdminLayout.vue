<template>
  <div class="admin-layout">
    <el-container>
      <el-aside width="220px">
        <div class="aside-header">
          <h2>管理后台</h2>
        </div>
        <el-menu
          :default-active="activeMenu"
          router
          background-color="#304156"
          text-color="#bfcbd9"
          active-text-color="#409EFF"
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
        <div style="position: absolute; bottom: 16px; left: 16px;">
          <el-button text style="color: #bfcbd9" @click="$router.push('/')">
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

const route = useRoute()
const activeMenu = computed(() => route.path)
</script>

<script lang="ts">
import { DataAnalysis, PictureFilled, UserFilled, Setting, ArrowLeft } from '@element-plus/icons-vue'
export default { components: { DataAnalysis, PictureFilled, UserFilled, Setting, ArrowLeft } }
</script>

<style scoped>
.admin-layout {
  min-height: 100vh;
}

.el-aside {
  background-color: #304156;
  min-height: 100vh;
  position: relative;
}

.aside-header {
  padding: 20px 16px;
  color: #fff;
  text-align: center;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
}

.aside-header h2 {
  font-size: 18px;
  font-weight: 600;
}

.el-main {
  background: #f0f2f5;
  min-height: 100vh;
  padding: 24px;
}
</style>
