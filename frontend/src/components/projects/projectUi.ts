import type { ProjectRecord } from '@/types/projects'

export function projectAccentClass(accent: ProjectRecord['accent']): string {
  switch (accent) {
    case 'violet':
      return 'from-violet-500/80 to-fuchsia-500/70'
    case 'teal':
      return 'from-teal-500/80 to-cyan-500/70'
    case 'amber':
      return 'from-amber-500/80 to-orange-500/70'
    case 'rose':
      return 'from-rose-500/80 to-pink-500/70'
    case 'sky':
      return 'from-sky-500/80 to-blue-500/70'
    default:
      return 'from-violet-500/80 to-fuchsia-500/70'
  }
}

export function projectAccentBorder(accent: ProjectRecord['accent']): string {
  switch (accent) {
    case 'violet':
      return 'border-l-violet-500'
    case 'teal':
      return 'border-l-teal-500'
    case 'amber':
      return 'border-l-amber-500'
    case 'rose':
      return 'border-l-rose-500'
    case 'sky':
      return 'border-l-sky-500'
    default:
      return 'border-l-violet-500'
  }
}

export function formatRelativeTime(iso: string): string {
  const d = new Date(iso).getTime()
  if (Number.isNaN(d)) return ''
  const diff = Date.now() - d
  const mins = Math.floor(diff / 60000)
  if (mins < 1) return '刚刚'
  if (mins < 60) return `${mins} 分钟前`
  const hours = Math.floor(mins / 60)
  if (hours < 24) return `${hours} 小时前`
  const days = Math.floor(hours / 24)
  if (days < 7) return `${days} 天前`
  const weeks = Math.floor(days / 7)
  if (weeks < 5) return `${weeks} 周前`
  return new Date(iso).toLocaleDateString()
}
