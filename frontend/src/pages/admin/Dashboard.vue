<template>
  <div class="dashboard">
    <h3>仪表盘</h3>

    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-statistic title="总图片数" :value="stats.total_images" />
      </el-col>
      <el-col :span="6">
        <el-statistic title="总用户数" :value="stats.total_users" />
      </el-col>
      <el-col :span="6">
        <el-statistic title="已用存储" :value="formatSize(stats.total_storage_used)" />
      </el-col>
      <el-col :span="6">
        <el-statistic title="OneDrive 总空间" :value="formatSize(stats.onedrive_total)" />
      </el-col>
    </el-row>

    <el-row :gutter="20" class="stats-row" v-if="stats.onedrive_total > 0">
      <el-col :span="24">
        <el-card>
          <template #header>OneDrive 存储用量</template>
          <el-progress
            :percentage="onedrivePercent"
            :color="onedrivePercent > 80 ? '#F56C6C' : '#409EFF'"
          />
          <div style="margin-top: 8px; color: #909399; font-size: 13px;">
            已用 {{ formatSize(stats.onedrive_used) }} / 共 {{ formatSize(stats.onedrive_total) }}
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="chart-card" v-if="stats.recent_uploads && stats.recent_uploads.length > 0">
      <template #header>最近30天上传统计</template>
      <div class="bar-chart">
        <div
          v-for="day in stats.recent_uploads"
          :key="day.date"
          class="bar-item"
        >
          <div class="bar" :style="{ height: barHeight(day.count) }" :title="`${day.date}: ${day.count} 张`"></div>
          <div class="bar-label">{{ day.date.slice(5) }}</div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { getStats, type DashboardStats } from '@/api/admin'

const stats = ref<DashboardStats>({
  total_images: 0,
  total_users: 0,
  total_storage_used: 0,
  onedrive_total: 0,
  onedrive_used: 0,
  recent_uploads: [],
})

const onedrivePercent = computed(() => {
  if (stats.value.onedrive_total <= 0) return 0
  return Math.round((stats.value.onedrive_used / stats.value.onedrive_total) * 100)
})

onMounted(async () => {
  try {
    stats.value = await getStats()
  } catch { /* empty */ }
})

function formatSize(bytes: number): string {
  if (!bytes || bytes === 0) return '0 B'
  if (bytes < 1024) return bytes + ' B'
  if (bytes < 1024 * 1024) return (bytes / 1024).toFixed(1) + ' KB'
  if (bytes < 1024 * 1024 * 1024) return (bytes / (1024 * 1024)).toFixed(1) + ' MB'
  return (bytes / (1024 * 1024 * 1024)).toFixed(2) + ' GB'
}

function barHeight(count: number): string {
  const max = Math.max(...stats.value.recent_uploads.map((d) => d.count), 1)
  return Math.max((count / max) * 120, 4) + 'px'
}
</script>

<style scoped>
.dashboard h3 {
  margin-bottom: 24px;
  font-size: 20px;
}

.stats-row {
  margin-bottom: 20px;
}

.stats-row .el-col {
  background: #fff;
  padding: 24px;
  border-radius: 8px;
  text-align: center;
}

.chart-card {
  margin-top: 0;
}

.bar-chart {
  display: flex;
  align-items: flex-end;
  gap: 2px;
  height: 160px;
  padding: 8px 0;
}

.bar-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
  justify-content: flex-end;
}

.bar {
  width: 100%;
  max-width: 30px;
  background: #409EFF;
  border-radius: 3px 3px 0 0;
  min-height: 4px;
  transition: height 0.3s;
}

.bar-label {
  font-size: 11px;
  color: #909399;
  margin-top: 4px;
  writing-mode: vertical-lr;
}
</style>
