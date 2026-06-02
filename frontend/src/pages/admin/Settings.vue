<template>
  <div class="admin-settings">
    <h3>系统设置</h3>

    <!-- Site Settings -->
    <el-card class="section">
      <template #header>站点设置</template>
      <el-form label-width="120px">
        <el-form-item label="站点名称">
          <el-input v-model="settings.site_name" placeholder="OneDrive Image Hosting" />
        </el-form-item>
        <el-form-item label="站点描述">
          <el-input v-model="settings.site_description" type="textarea" placeholder="一个简单的图床服务" />
        </el-form-item>
        <el-form-item label="Logo URL">
          <el-input v-model="settings.site_logo_url" placeholder="https://..." />
        </el-form-item>
        <el-form-item label="站点 URL">
          <el-input v-model="settings.site_url" placeholder="https://your-domain.com" />
        </el-form-item>
        <el-form-item label="访客上传">
          <el-switch v-model="guestUpload" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveSiteSettings" :loading="saving">保存站点设置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- OneDrive Settings -->
    <el-card class="section">
      <template #header>
        <span>OneDrive 配置</span>
        <el-tag :type="odStatus.configured ? 'success' : 'warning'" size="small" style="margin-left: 12px;">
          {{ odStatus.configured ? '已连接' : '未连接' }}
        </el-tag>
      </template>
      <el-form label-width="140px">
        <el-form-item label="Client ID">
          <el-input v-model="odSettings.client_id" placeholder="Azure AD Application ID" />
        </el-form-item>
        <el-form-item label="Client Secret">
          <el-input v-model="odSettings.client_secret" type="password" placeholder="Azure AD Client Secret" show-password />
        </el-form-item>
        <el-form-item label="Redirect URI">
          <el-input v-model="odSettings.redirect_uri" placeholder="https://your-domain.com/api/admin/onedrive/callback" />
        </el-form-item>
        <el-form-item label="Region">
          <el-select v-model="odSettings.region">
            <el-option label="Global" value="global" />
            <el-option label="中国 (21Vianet)" value="cn" />
            <el-option label="US Government" value="us" />
            <el-option label="Germany" value="de" />
          </el-select>
        </el-form-item>
        <el-form-item label="基础路径">
          <el-input v-model="odSettings.base_path" placeholder="/Images" />
        </el-form-item>
        <el-form-item label="API 代理地址">
          <el-input v-model="odSettings.api_url" placeholder="https://api.oplist.org/onedrive/renewapi" />
          <div style="font-size: 12px; color: #909399; margin-top: 4px;">
            使用 OpenList 等代理服务时可填写，无需填写 Client ID/Secret
          </div>
        </el-form-item>
        <el-form-item label="API Token">
          <el-input v-model="odSettings.api_token" type="password" placeholder="代理服务的 API 认证 token" show-password />
          <div style="font-size: 12px; color: #909399; margin-top: 4px;">
            代理服务的认证令牌（OpenList 后台 → 设置 → token）
          </div>
        </el-form-item>
        <el-form-item label="Access Token">
          <el-input v-model="odSettings.access_token" type="textarea" :rows="3" placeholder="直接粘贴 access_token（跳过刷新步骤）。有效期约1小时，过期后需重新填写。" />
        </el-form-item>
        <el-form-item label="Refresh Token">
          <el-input v-model="odSettings.refresh_token" type="textarea" :rows="3" placeholder="直接粘贴 refresh_token（代理模式）" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveODSettings" :loading="saving">保存 OneDrive 配置</el-button>
          <el-button @click="getAuthURL" :loading="gettingURL" :disabled="!odSettings.client_id && !odSettings.api_url">
            获取授权链接
          </el-button>
        </el-form-item>
        <el-form-item v-if="authURL">
          <div class="auth-url-box">
            <p>点击下方链接授权 OneDrive 访问：</p>
            <el-link type="primary" :href="authURL" target="_blank">{{ authURL }}</el-link>
            <p style="margin-top: 12px;">授权完成后，将回调 URL 中的 <code>code</code> 参数粘贴到下方：</p>
            <div style="display: flex; gap: 8px; margin-top: 8px;">
              <el-input v-model="authCode" placeholder="粘贴 authorization code" />
              <el-button type="success" @click="handleCallback" :loading="saving">完成授权</el-button>
            </div>
          </div>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- Upload Settings -->
    <el-card class="section">
      <template #header>上传设置</template>
      <el-form label-width="140px">
        <el-form-item label="最大文件大小 (MB)">
          <el-input-number v-model="uploadSettings.max_file_size" :min="1" :max="100" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveUploadSettings" :loading="saving">保存上传设置</el-button>
        </el-form-item>
      </el-form>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted } from 'vue'
import { ElMessage } from 'element-plus'
import { getSettings, updateSettings, getOneDriveAuthURL, oneDriveCallback, getOneDriveStatus } from '@/api/admin'
import type { SiteConfig } from '@/api/public'

const saving = ref(false)
const gettingURL = ref(false)

const settings = reactive({
  site_name: '',
  site_description: '',
  site_logo_url: '',
  site_url: '',
})

const guestUpload = ref(false)

const odSettings = reactive({
  client_id: '',
  client_secret: '',
  redirect_uri: '',
  region: 'global',
  base_path: '/Images',
  api_url: '',
  api_token: '',
  access_token: '',
  refresh_token: '',
})

const odStatus = ref({ configured: false, has_client_id: false })

const uploadSettings = reactive({
  max_file_size: 20,
})

const authURL = ref('')
const authCode = ref('')

onMounted(async () => {
  try {
    const allSettings = await getSettings()
    settings.site_name = allSettings.site_name || ''
    settings.site_description = allSettings.site_description || ''
    settings.site_logo_url = allSettings.site_logo_url || ''
    settings.site_url = allSettings.site_url || ''
    guestUpload.value = allSettings.guest_upload === 'true'

    odSettings.client_id = allSettings.onedrive_client_id || ''
    odSettings.client_secret = '' // Never expose secret
    odSettings.redirect_uri = allSettings.onedrive_redirect_uri || ''
    odSettings.region = allSettings.onedrive_region || 'global'
    odSettings.base_path = allSettings.onedrive_base_path || '/Images'
    odSettings.api_url = allSettings.onedrive_api_url || ''
    odSettings.api_token = allSettings.onedrive_api_token ? '***' : ''
    odSettings.access_token = allSettings.onedrive_access_token ? '***' : ''
    odSettings.refresh_token = allSettings.onedrive_refresh_token ? '***' : '' // Mask existing token

    if (allSettings.max_file_size) {
      uploadSettings.max_file_size = parseInt(allSettings.max_file_size) / (1024 * 1024)
    }

    odStatus.value = await getOneDriveStatus()
  } catch { /* empty */ }
})

async function saveSiteSettings() {
  saving.value = true
  try {
    await updateSettings({
      site_name: settings.site_name,
      site_description: settings.site_description,
      site_logo_url: settings.site_logo_url,
      site_url: settings.site_url,
      guest_upload: guestUpload.value ? 'true' : 'false',
    })
    ElMessage.success('站点设置已保存')
  } finally {
    saving.value = false
  }
}

async function saveODSettings() {
  saving.value = true
  try {
    const data: Record<string, string> = {
      onedrive_client_id: odSettings.client_id,
      onedrive_redirect_uri: odSettings.redirect_uri,
      onedrive_region: odSettings.region,
      onedrive_base_path: odSettings.base_path,
      onedrive_api_url: odSettings.api_url,
    }
    if (odSettings.client_secret && odSettings.client_secret !== '***') {
      data.onedrive_client_secret = odSettings.client_secret
    }
    if (odSettings.api_token && odSettings.api_token !== '***') {
      data.onedrive_api_token = odSettings.api_token
    }
    if (odSettings.access_token && odSettings.access_token !== '***') {
      data.onedrive_access_token = odSettings.access_token
    }
    if (odSettings.refresh_token && odSettings.refresh_token !== '***') {
      data.onedrive_refresh_token = odSettings.refresh_token
    }
    await updateSettings(data)
    ElMessage.success('OneDrive 配置已保存')
    odStatus.value = await getOneDriveStatus()
  } finally {
    saving.value = false
  }
}

async function saveUploadSettings() {
  saving.value = true
  try {
    await updateSettings({
      max_file_size: String(uploadSettings.max_file_size * 1024 * 1024),
    })
    ElMessage.success('上传设置已保存')
  } finally {
    saving.value = false
  }
}

async function getAuthURL() {
  gettingURL.value = true
  try {
    const result = await getOneDriveAuthURL()
    authURL.value = result.url
    window.open(result.url, '_blank')
  } finally {
    gettingURL.value = false
  }
}

async function handleCallback() {
  if (!authCode.value) {
    ElMessage.warning('请粘贴授权码')
    return
  }
  saving.value = true
  try {
    await oneDriveCallback(authCode.value)
    ElMessage.success('OneDrive 授权成功')
    authURL.value = ''
    authCode.value = ''
    odStatus.value = await getOneDriveStatus()
  } finally {
    saving.value = false
  }
}
</script>

<style scoped>
.admin-settings h3 {
  font-size: 20px;
  margin-bottom: 24px;
}

.section {
  margin-bottom: 24px;
}

.auth-url-box {
  background: #f5f7fa;
  padding: 16px;
  border-radius: 8px;
  width: 100%;
}

.auth-url-box p {
  margin: 0 0 8px 0;
}

.auth-url-box code {
  background: #e6e8eb;
  padding: 2px 6px;
  border-radius: 3px;
}
</style>
