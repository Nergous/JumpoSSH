import { fitSize } from '../models/appearance'

/**
 * Reads any picture the browser can show and returns it no larger than a big screen, as WebP. Drawing it
 * anew also drops everything else a file may carry (an SVG's scripts, a photo's location).
 */
export async function preparePicture(file: Blob): Promise<Blob> {
  const url = URL.createObjectURL(file)
  try {
    const img = new Image()
    img.src = url
    await img.decode()
    const size = fitSize(img.naturalWidth, img.naturalHeight)
    const canvas = Object.assign(document.createElement('canvas'), size)
    canvas.getContext('2d')!.drawImage(img, 0, 0, size.width, size.height)
    return await new Promise<Blob>((resolve, reject) => canvas.toBlob((b) => (b ? resolve(b) : reject(new Error('toBlob'))), 'image/webp', 0.86))
  } finally {
    URL.revokeObjectURL(url)
  }
}
