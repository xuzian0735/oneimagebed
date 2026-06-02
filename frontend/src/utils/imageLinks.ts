import type { ImageItem, LinkFormats } from '@/api/images'

export function getPublicImageUrl(image: Pick<ImageItem, 'id' | 'filename'>, origin = window.location.origin): string {
  return `${origin}/api/public/image/${image.id}/${image.filename}`
}

export function createImageLinks(image: ImageItem, origin = window.location.origin): LinkFormats {
  const url = getPublicImageUrl(image, origin)

  return {
    url,
    markdown: `![${image.original_name}](${url})`,
    bbcode: `[img]${url}[/img]`,
    html: `<img src="${url}" alt="${image.original_name}" />`,
    direct: image.direct_url,
  }
}
