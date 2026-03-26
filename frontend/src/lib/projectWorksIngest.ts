import type { Message } from '@/types/lginx'
import type { ProjectWorkKind } from '@/types/projects'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { useProjectWorkspaceStore } from '@/stores/projectWorkspaceStore'

export type WorkIngestItem = {
  title: string
  snippet: string
  threadId: string
  virtualPath?: string
  kind: ProjectWorkKind
  sourceMessageId?: string
}

function hasDocExt(path: string): boolean {
  return /\.(html?|md|markdown|pptx?|ppt|pdf)(\?|#|$)/i.test(path)
}

function basename(p: string): string {
  const s = p.replace(/\\/g, '/')
  const i = s.lastIndexOf('/')
  return i >= 0 ? s.slice(i + 1) : s
}

/** Normalize path for GET /threads/:id/artifacts/:path */
export function normalizeArtifactVirtualPath(raw: string): string {
  let s = raw.trim().replace(/^['"`]+|['"`]+$/g, '')
  s = s.replace(/^\.\//, '')
  try {
    if (s.startsWith('http://') || s.startsWith('https://')) {
      const u = new URL(s)
      const marker = '/artifacts/'
      const i = u.pathname.indexOf(marker)
      if (i >= 0) {
        return decodeURIComponent(u.pathname.slice(i + marker.length).replace(/^\//, ''))
      }
    }
  } catch {
    /* ignore */
  }
  s = s.replace(/^\/+/, '')
  if (/^data\//i.test(s)) {
    s = `mnt/user-data/workspace/${s.slice(5).replace(/^\/+/, '')}`
  } else if (/^workspace\//i.test(s) && !/^mnt\//i.test(s)) {
    s = `mnt/user-data/${s}`
  }
  return s
}

export function kindFromFilename(name: string): ProjectWorkKind {
  const lower = name.toLowerCase()
  if (lower.endsWith('.html') || lower.endsWith('.htm')) return 'html'
  if (lower.endsWith('.md') || lower.endsWith('.markdown')) return 'markdown'
  if (lower.endsWith('.ppt') || lower.endsWith('.pptx')) return 'ppt'
  if (lower.endsWith('.pdf')) return 'pdf'
  return 'other'
}

function extractPathsFromText(
  content: string
): Array<{ name: string; virtualPath: string; snippet: string }> {
  const out: Array<{ name: string; virtualPath: string; snippet: string }> = []
  if (!content || content.length > 500_000) return out
  const seen = new Set<string>()

  const pushPath = (raw: string, hint: string) => {
    let virtualPath = normalizeArtifactVirtualPath(raw)
    if (!virtualPath || virtualPath.length < 2 || seen.has(virtualPath)) return
    if (/^https?:\/\//i.test(virtualPath) && !virtualPath.toLowerCase().includes('/artifacts/')) {
      return
    }
    if (!hasDocExt(virtualPath)) return
    if (!/^mnt\//i.test(virtualPath)) {
      const rel = virtualPath.replace(/^\.?\//, '')
      virtualPath = rel.includes('/')
        ? `mnt/user-data/${rel}`
        : `mnt/user-data/workspace/${rel}`
    }
    if (seen.has(virtualPath)) return
    seen.add(virtualPath)
    const name = basename(virtualPath)
    out.push({
      name,
      virtualPath,
      snippet: hint,
    })
  }

  const mdLink = /\[([^\]]*)]\(\s*([^)\s]+?)\s*\)/g
  let m: RegExpExecArray | null
  while ((m = mdLink.exec(content)) !== null) {
    const path = m[2]
    if (path && hasDocExt(path)) pushPath(path, '链接引用')
  }

  const bare = /\b([\w\-./\\]+\.(?:html?|md|markdown|pptx?|ppt|pdf))\b/gi
  while ((m = bare.exec(content)) !== null) {
    pushPath(m[1], '对话正文')
  }

  const urlRe = /https?:\/\/[^\s)'"`]+?\/artifacts\/[^\s)'"`]+/gi
  while ((m = urlRe.exec(content)) !== null) {
    pushPath(m[0], '产物链接')
  }

  const filepathJson =
    /"(?:filepath|file_path|path)"\s*:\s*"([^"]+\.(?:html?|md|markdown|pptx?|ppt|pdf))"/gi
  while ((m = filepathJson.exec(content)) !== null) {
    pushPath(m[1], '工具输出')
  }

  return out
}

export function extractWorksFromMessages(messages: Message[], threadId: string): WorkIngestItem[] {
  const out: WorkIngestItem[] = []
  const seen = new Set<string>()

  const add = (it: WorkIngestItem) => {
    const key = it.virtualPath
      ? `${it.threadId}::${it.virtualPath}`
      : `${it.threadId}::${it.sourceMessageId ?? ''}::${it.title}::${it.snippet.slice(0, 80)}`
    if (seen.has(key)) return
    seen.add(key)
    out.push(it)
  }

  for (const msg of messages) {
    if (msg.role !== 'assistant') continue
    const mid = msg.id
    if (msg.files?.length) {
      for (const f of msg.files) {
        const raw = (f ?? '').trim()
        if (!raw) continue
        const vp = normalizeArtifactVirtualPath(raw)
        if (!vp || !hasDocExt(vp)) continue
        add({
          title: basename(vp),
          snippet: `会话附件 · ${vp}`,
          threadId,
          virtualPath: vp,
          kind: kindFromFilename(vp),
          sourceMessageId: mid,
        })
      }
    }
    for (const hit of extractPathsFromText(msg.content ?? '')) {
      add({
        title: hit.name,
        snippet:
          hit.snippet === '对话正文' ? `来源：${hit.virtualPath}` : `${hit.snippet} · ${hit.virtualPath}`,
        threadId,
        virtualPath: hit.virtualPath,
        kind: kindFromFilename(hit.name),
        sourceMessageId: mid,
      })
    }
  }

  return out
}

/** 从已加载消息中解析产物并合并进项目「作品」（需线程 metadata.project_id） */
export function ingestProjectWorksForThread(threadId: string): void {
  const chat = useLginxChatStore.getState()
  const projectStore = useProjectWorkspaceStore.getState()
  const thread = (chat.threads ?? []).find((t) => t.id === threadId)
  const projectId = thread?.metadata?.project_id?.trim()
  if (!projectId || !projectStore.projects[projectId]) return

  const messages = chat.messages[threadId] ?? []
  if (messages.length === 0) return

  const items = extractWorksFromMessages(messages, threadId)
  if (items.length === 0) return

  projectStore.mergeWorksFromIngest(projectId, items)
}
