import api from './index'

export interface SiteConfig {
  site_name: string
  site_desc: string
  logo_url: string
  site_url: string
  guest_upload: string
  max_file_size: string
}

export function getSiteConfig(): Promise<SiteConfig> {
  return api.get('/public/site-config')
}
