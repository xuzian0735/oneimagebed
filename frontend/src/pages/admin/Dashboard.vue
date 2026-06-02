<template>
  <div class="dashboard">
    <div class="page-header">
      <div>
        <p class="section-kicker">Overview</p>
        <h2>仪表盘</h2>
      </div>
      <span>系统运行概览</span>
    </div>

    <el-row :gutter="20" class="stats-row">
      <el-col :xs="24" :sm="12" :lg="6">
        <div class="stat-card">
          <el-statistic title="总图片数" :value="stats.total_images" />
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <div class="stat-card">
          <el-statistic title="总用户数" :value="stats.total_users" />
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <div class="stat-card">
          <el-statistic title="已用存储" :value="formatFileSize(stats.total_storage_used)" />
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :lg="6">
        <div class="stat-card">
          <el-statistic title="OneDrive 总空间" :value="formatFileSize(stats.onedrive_total)" />
        </div>
      </el-col>
    </el-row>

    <el-row :gutter="20" class="stats-row" v-if="stats.onedrive_total > 0">
      <el-col :span="24">
        <el-card class="panel-card">
          <template #header>OneDrive 存储用量</template>
          <el-progress
            :percentage="onedrivePercent"
            :color="onedrivePercent > 80 ? '#F56C6C' : '#409EFF'"
          />
          <div class="storage-caption">
            已用 {{ formatFileSize(stats.onedrive_used) }} / 共 {{ formatFileSize(stats.onedrive_total) }}
          </div>
        </el-card>
      </el-col>
    </el-row>

    <el-card class="chart-card panel-card" v-if="stats.recent_uploads && stats.recent_uploads.length > 0">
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
import { formatFileSize } from '@/utils/format'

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

function barHeight(count: number): string {
  const max = Math.max(...stats.value.recent_uploads.map((d) => d.count), 1)
  return Math.max((count / max) * 120, 4) + 'px'
}
</script>

<style scoped>
.page-header {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 20px;
  margin-bottom: 20px;
}

.section-kicker {
  color: var(--app-accent, #0f766e);
  font-size: 12px;
  font-weight: 700;
  line-height: 1.4;
}

.page-header h2 {
  margin-top: 2px;
  color: var(--app-text, #1f2a37);
  font-size: 24px;
  line-height: 1.3;
}

.page-header span {
  color: var(--app-text-muted, #6b7886);
  font-size: 13px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  padding: 24px;
  background: #fff;
  border: 1px solid var(--app-border, #dfe7ee);
  border-radius: 8px;
  text-align: center;
  box-shadow: 0 8px 20px rgba(31, 42, 55, 0.05);
}

.panel-card {
  border-color: var(--app-border, #dfe7ee);
}

.chart-card {
  margin-top: 0;
}

.storage-caption {
  margin-top: 8px;
  color: #909399;
  font-size: 13px;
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
