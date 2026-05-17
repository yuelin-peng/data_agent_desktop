import { toPng } from 'html-to-image'

export async function captureViewport(element: HTMLElement, options: { pixelRatio?: number } = {}): Promise<string> {
  return toPng(element, {
    pixelRatio: options.pixelRatio || window.devicePixelRatio * 2,
    quality: 0.95,
    backgroundColor: '#ffffff'
  })
}

export async function captureFullPage(element: HTMLElement, options: { pixelRatio?: number } = {}): Promise<string> {
  const originalHeight = element.style.height
  const scrollHeight = element.scrollHeight

  element.style.height = `${scrollHeight}px`

  try {
    return await toPng(element, {
      pixelRatio: options.pixelRatio || window.devicePixelRatio * 2,
      quality: 0.95,
      backgroundColor: '#ffffff',
      height: scrollHeight
    })
  } finally {
    element.style.height = originalHeight
  }
}

export function dataUrlToBlob(dataUrl: string): Blob {
  const arr = dataUrl.split(',')
  const mime = arr[0].match(/:(.*?);/)?.[1] || 'image/png'
  const bstr = atob(arr[1])
  let n = bstr.length
  const u8arr = new Uint8Array(n)
  while (n--) {
    u8arr[n] = bstr.charCodeAt(n)
  }
  return new Blob([u8arr], { type: mime })
}
