const PALETTE = [
  '#3370ff',
  '#00b8d9',
  '#36b37e',
  '#ff8b00',
  '#6554c0',
  '#f54a45',
  '#00875a',
  '#0052cc',
  '#c9372c',
  '#5e6c84'
]

/** 用名字做稳定散列，保证同一个人头像底色永远一致 */
export function avatarColor(seed: string): string {
  let hash = 0
  for (let i = 0; i < seed.length; i++) {
    hash = (hash * 31 + seed.charCodeAt(i)) >>> 0
  }
  return PALETTE[hash % PALETTE.length]
}

/** 中文取首字，英文取首字母大写 */
export function avatarText(name: string): string {
  const trimmed = (name || '').trim()
  if (!trimmed) return '?'
  const first = Array.from(trimmed)[0]
  return /[a-zA-Z]/.test(first) ? first.toUpperCase() : first
}

export function avatarUrl(avatar: string, name: string): string {
  if (avatar) return avatar
  return ''
}

export function isImageAvatar(avatar: string): boolean {
  return !!avatar && /^(https?:|data:)/.test(avatar)
}
