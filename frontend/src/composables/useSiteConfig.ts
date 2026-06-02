import { ref } from 'vue'
import { getSiteConfig } from '@/api/public'

export function useSiteConfig() {
  const siteName = ref('OneDrive 图床')
  const maxSizeMb = ref(20)

  async function loadSiteConfig() {
    try {
      const config = await getSiteConfig()
      const bytes = Number.parseInt(config.max_file_size, 10)

      if (config.site_name) siteName.value = config.site_name
      if (Number.isFinite(bytes) && bytes > 0) {
        maxSizeMb.value = Math.round(bytes / (1024 * 1024))
      }
    } catch {
      // Keep defaults when public config is unavailable.
    }
  }

  return {
    siteName,
    maxSizeMb,
    loadSiteConfig,
  }
}
