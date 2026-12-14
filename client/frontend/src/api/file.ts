import { api } from './request'
import type { FileCheckResp, FileItem } from '@/types'

async function sha256(file: File): Promise<string> {
  if (!globalThis.crypto?.subtle) {
    throw new Error('当前环境不支持文件哈希计算，请使用 localhost 或 HTTPS 访问')
  }
  const buffer = await file.arrayBuffer()
  const digest = await crypto.subtle.digest('SHA-256', buffer)
  return Array.from(new Uint8Array(digest))
    .map((b) => b.toString(16).padStart(2, '0'))
    .join('')
}

export function checkFile(hash: string, size: number, mime: string) {
  return api.post<FileCheckResp>('/files/check', { hash, size, mime })
}

/** 先查重再上传；同一内容只落盘一次。 */
export async function uploadFile(
  file: File,
  kind: 'image' | 'file' | 'voice' = 'file',
  duration = 0
): Promise<FileItem> {
  const hash = await sha256(file)
  const checked = await checkFile(hash, file.size, file.type || 'application/octet-stream')
  if (checked.hit && checked.file) return checked.file

  const form = new FormData()
  form.append('file', file)
  form.append('hash', hash)
  form.append('kind', kind)
  form.append('mime', file.type || 'application/octet-stream')
  form.append('duration', String(duration))
  return api.upload<FileItem>('/files/upload', form)
}
