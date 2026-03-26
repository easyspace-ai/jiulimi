import { create } from 'zustand'
import { immer } from 'zustand/middleware/immer'
import { lginxApi } from '@/services/lginxApi'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import type { ProjectRecord, ProjectWork, ViewingProjectArtifact } from '@/types/projects'
import type { WorkIngestItem } from '@/lib/projectWorksIngest'

export type { ProjectRecord, ProjectSession, ProjectUpload, ProjectWork } from '@/types/projects'

const STORAGE_KEY = 'lgx-project-workspace-v1'

export type ProjectSidebarTab = 'sessions' | 'uploads' | 'works'

type State = {
  projects: Record<string, ProjectRecord>
  projectOrder: string[]
  activeProjectId: string | null
  projectSidebarTab: ProjectSidebarTab
  dashboardFilter: 'active' | 'archived'
  /** 会话产物在中间栏预览 */
  viewingArtifact: ViewingProjectArtifact | null
}

type Actions = {
  hydrate: () => Promise<void>
  persist: () => void
  createProject: (title?: string) => string
  updateProject: (id: string, patch: Partial<Omit<ProjectRecord, 'id'>>) => void
  archiveProject: (id: string, archived: boolean) => void
  deleteProject: (id: string) => void
  openProject: (id: string | null) => void
  setProjectSidebarTab: (tab: ProjectSidebarTab) => void
  setDashboardFilter: (f: 'active' | 'archived') => void
  updateDocument: (projectId: string, markdown: string) => void
  addSession: (projectId: string, title: string) => string
  setSessionThreadId: (projectId: string, sessionId: string, threadId: string) => void
  /** 当 harness 写入 thread.metadata.title 后，同步到绑定了该 thread 的项目会话（用于侧栏与 workspace 持久化）。 */
  syncSessionTitleFromThread: (threadId: string, title: string) => void
  addUpload: (projectId: string, name: string) => void
  addWork: (projectId: string, title: string, snippet: string) => string
  mergeWorksFromIngest: (projectId: string, items: WorkIngestItem[]) => void
  updateProjectWork: (
    projectId: string,
    workId: string,
    patch: Partial<Pick<ProjectWork, 'title' | 'snippet' | 'kind'>>
  ) => void
  openArtifactInEditor: (projectId: string, work: ProjectWork) => Promise<void>
  closeArtifactView: () => void
  applyArtifactToProjectDocument: (projectId: string) => void
}

const accents: ProjectRecord['accent'][] = ['violet', 'teal', 'amber', 'rose', 'sky']

function nowIso() {
  return new Date().toISOString()
}

function shortId() {
  return `p-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 8)}`
}

function seedProjects(): { projects: Record<string, ProjectRecord>; order: string[] } {
  const chaos: ProjectRecord = {
    id: 'seed-chaos',
    title: 'Chaos',
    description: '知识库与灵感草稿',
    archived: false,
    updatedAt: nowIso(),
    createdAt: nowIso(),
    accent: 'violet',
    documentMarkdown: `# Chaos\n\n在此记录项目想法与正文。\n`,
    sessions: [
      { id: 's1', title: '通用会话', updatedAt: nowIso() },
      { id: 's2', title: 'Skill: Create board with AI', updatedAt: nowIso() },
    ],
    uploads: [{ id: 'u1', name: '参考文档.pdf', addedAt: nowIso() }],
    works: [
      {
        id: 'w1',
        title: '小红书文案草案',
        snippet: '提取视频内容并创作…',
        createdAt: nowIso(),
      },
    ],
  }
  const board: ProjectRecord = {
    id: 'seed-board',
    title: 'AI 看板',
    description: '流程与看板笔记',
    archived: false,
    updatedAt: nowIso(),
    createdAt: nowIso(),
    accent: 'teal',
    documentMarkdown: `# AI 看板\n\n- 待办\n- 进行中\n`,
    sessions: [],
    uploads: [],
    works: [],
  }
  return {
    projects: { [chaos.id]: chaos, [board.id]: board },
    order: [chaos.id, board.id],
  }
}

function saveLocalFromState(s: State) {
  try {
    localStorage.setItem(
      STORAGE_KEY,
      JSON.stringify({
        projects: s.projects,
        projectOrder: s.projectOrder,
        dashboardFilter: s.dashboardFilter,
        activeProjectId: s.activeProjectId,
        projectSidebarTab: s.projectSidebarTab,
      })
    )
  } catch {
    /* ignore */
  }
}

let remoteTimer: ReturnType<typeof setTimeout> | undefined
function scheduleRemoteWorkspacePut(get: () => State) {
  clearTimeout(remoteTimer)
  remoteTimer = setTimeout(() => {
    const st = get()
    void lginxApi
      .putProjectsWorkspace({
        projects: st.projects,
        projectOrder: st.projectOrder,
      })
      .catch(() => {
        /* offline or server down */
      })
  }, 450)
}

function readLocalParsed(): Partial<State> | null {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (!raw) return null
    return JSON.parse(raw) as Partial<State>
  } catch {
    return null
  }
}

function applyLocalPrefs(set: (fn: (s: State) => void) => void, local: Partial<State> | null) {
  if (!local) return
  set((s) => {
    if (local.dashboardFilter === 'archived' || local.dashboardFilter === 'active') {
      s.dashboardFilter = local.dashboardFilter
    }
    if (local.projectSidebarTab === 'sessions' || local.projectSidebarTab === 'uploads' || local.projectSidebarTab === 'works') {
      s.projectSidebarTab = local.projectSidebarTab
    }
  })
}

export const useProjectWorkspaceStore = create<State & Actions>()(
  immer((set, get) => ({
    projects: {},
    projectOrder: [],
    activeProjectId: null,
    projectSidebarTab: 'sessions',
    dashboardFilter: 'active',
    viewingArtifact: null,

    hydrate: async () => {
      const local = readLocalParsed()

      try {
        const remote = await lginxApi.getProjectsWorkspace()
        const count = remote.projects ? Object.keys(remote.projects).length : 0
        if (count > 0) {
          set((s) => {
            s.projects = remote.projects as Record<string, ProjectRecord>
            s.projectOrder = remote.projectOrder ?? []
            s.activeProjectId = null
          })
          applyLocalPrefs(set, local)
          set((s) => {
            const ap = local?.activeProjectId
            if (ap && s.projects[ap]) {
              s.activeProjectId = ap
            }
          })
          saveLocalFromState(get())
          return
        }
      } catch {
        /* use local / seed below */
      }

      if (local?.projects && Object.keys(local.projects).length > 0) {
        set((s) => {
          s.projects = local.projects as Record<string, ProjectRecord>
          s.projectOrder = (local.projectOrder as string[]) ?? []
          s.activeProjectId = (local.activeProjectId as string | null) ?? null
          if (local.dashboardFilter === 'archived' || local.dashboardFilter === 'active') {
            s.dashboardFilter = local.dashboardFilter
          }
          if (
            local.projectSidebarTab === 'sessions' ||
            local.projectSidebarTab === 'uploads' ||
            local.projectSidebarTab === 'works'
          ) {
            s.projectSidebarTab = local.projectSidebarTab
          }
        })
        saveLocalFromState(get())
        try {
          await lginxApi.putProjectsWorkspace({
            projects: get().projects,
            projectOrder: get().projectOrder,
          })
        } catch {
          /* ignore */
        }
        return
      }

      const seed = seedProjects()
      set((s) => {
        s.projects = seed.projects
        s.projectOrder = seed.order
        s.activeProjectId = null
      })
      applyLocalPrefs(set, local)
      saveLocalFromState(get())
      try {
        await lginxApi.putProjectsWorkspace({
          projects: get().projects,
          projectOrder: get().projectOrder,
        })
      } catch {
        /* ignore */
      }
    },

    persist: () => {
      saveLocalFromState(get())
      scheduleRemoteWorkspacePut(get)
    },

    createProject: (title = '新建项目') => {
      const id = shortId()
      const t = nowIso()
      const accent = accents[get().projectOrder.length % accents.length]
      set((s) => {
        s.projects[id] = {
          id,
          title,
          description: '',
          archived: false,
          updatedAt: t,
          createdAt: t,
          accent,
          documentMarkdown: `# ${title}\n\n`,
          sessions: [{ id: `sess-${Date.now()}`, title: '新会话', updatedAt: t }],
          uploads: [],
          works: [],
        }
        s.projectOrder.unshift(id)
        s.activeProjectId = id
        s.projectSidebarTab = 'sessions'
      })
      get().persist()
      return id
    },

    updateProject: (id, patch) => {
      set((s) => {
        const p = s.projects[id]
        if (!p) return
        Object.assign(p, patch, { updatedAt: nowIso() })
      })
      get().persist()
    },

    archiveProject: (id, archived) => {
      set((s) => {
        const p = s.projects[id]
        if (!p) return
        p.archived = archived
        p.updatedAt = nowIso()
      })
      get().persist()
    },

    deleteProject: (id) => {
      set((s) => {
        delete s.projects[id]
        s.projectOrder = s.projectOrder.filter((x) => x !== id)
        if (s.activeProjectId === id) {
          s.activeProjectId = null
        }
      })
      get().persist()
    },

    openProject: (id) => {
      set((s) => {
        s.activeProjectId = id
        if (id) {
          s.projectSidebarTab = 'sessions'
          const p = s.projects[id]
          if (p) p.updatedAt = nowIso()
        }
      })
      saveLocalFromState(get())
      if (!id) {
        useLginxChatStore.getState().selectThread(null)
        set((s) => {
          s.viewingArtifact = null
        })
      } else if (get().projects[id]) {
        scheduleRemoteWorkspacePut(get)
      }
    },

    setProjectSidebarTab: (tab) => {
      set((s) => {
        s.projectSidebarTab = tab
      })
      saveLocalFromState(get())
    },

    setDashboardFilter: (f) => {
      set((s) => {
        s.dashboardFilter = f
      })
      saveLocalFromState(get())
    },

    updateDocument: (projectId, markdown) => {
      set((s) => {
        const p = s.projects[projectId]
        if (!p) return
        p.documentMarkdown = markdown
        p.updatedAt = nowIso()
      })
      get().persist()
    },

    addSession: (projectId, title) => {
      const sid = `sess-${Date.now()}`
      const t = nowIso()
      set((s) => {
        const p = s.projects[projectId]
        if (!p) return
        p.sessions.unshift({ id: sid, title, updatedAt: t })
        p.updatedAt = t
      })
      get().persist()
      return sid
    },

    setSessionThreadId: (projectId, sessionId, threadId) => {
      set((s) => {
        const p = s.projects[projectId]
        if (!p) return
        const sess = p.sessions.find((x) => x.id === sessionId)
        if (sess) {
          sess.threadId = threadId
          sess.updatedAt = nowIso()
        }
        p.updatedAt = nowIso()
      })
      get().persist()
    },

    syncSessionTitleFromThread: (threadId, title) => {
      const trimmed = title.trim()
      if (!threadId || !trimmed) return
      let changed = false
      set((s) => {
        for (const p of Object.values(s.projects)) {
          const sess = p.sessions.find((x) => x.threadId === threadId)
          if (!sess || sess.title === trimmed) continue
          const t = nowIso()
          sess.title = trimmed
          sess.updatedAt = t
          p.updatedAt = t
          changed = true
          break
        }
      })
      if (changed) get().persist()
    },

    addUpload: (projectId, name) => {
      const t = nowIso()
      set((s) => {
        const p = s.projects[projectId]
        if (!p) return
        p.uploads.unshift({ id: `up-${Date.now()}`, name, addedAt: t })
        p.updatedAt = t
      })
      get().persist()
    },

    addWork: (projectId, title, snippet) => {
      const wid = `wk-${Date.now()}`
      const t = nowIso()
      let added = false
      set((s) => {
        const p = s.projects[projectId]
        if (!p) return
        added = true
        p.works.unshift({ id: wid, title, snippet, createdAt: t, kind: 'markdown' })
        p.updatedAt = t
      })
      if (added) get().persist()
      return added ? wid : ''
    },

    mergeWorksFromIngest: (projectId, items) => {
      set((s) => {
        const p = s.projects[projectId]
        if (!p) return
        const existingKeys = new Set(
          p.works.map((w) =>
            w.virtualPath && w.threadId ? `${w.threadId}::${w.virtualPath}` : `id:${w.id}`
          )
        )
        for (const it of items) {
          const key = it.virtualPath
            ? `${it.threadId}::${it.virtualPath}`
            : `${it.threadId}::${it.sourceMessageId ?? 'na'}::${it.title}`
          if (existingKeys.has(key)) continue
          existingKeys.add(key)
          p.works.unshift({
            id: `wk-${Date.now()}-${Math.random().toString(36).slice(2, 9)}`,
            title: it.title,
            snippet: it.snippet.slice(0, 500),
            createdAt: nowIso(),
            threadId: it.threadId,
            virtualPath: it.virtualPath,
            kind: it.kind,
            sourceMessageId: it.sourceMessageId,
          })
        }
        p.updatedAt = nowIso()
      })
      get().persist()
    },

    updateProjectWork: (projectId, workId, patch) => {
      set((s) => {
        const p = s.projects[projectId]
        if (!p) return
        const w = p.works.find((x) => x.id === workId)
        if (!w) return
        if (patch.title !== undefined) w.title = patch.title
        if (patch.snippet !== undefined) w.snippet = patch.snippet
        if (patch.kind !== undefined) w.kind = patch.kind
        p.updatedAt = nowIso()
        const va = s.viewingArtifact
        if (va && va.projectId === projectId && va.workId === workId) {
          if (patch.title !== undefined) va.title = patch.title
          if (patch.snippet !== undefined) va.content = patch.snippet
        }
      })
      get().persist()
    },

    openArtifactInEditor: async (projectId, work) => {
      const kind = work.kind ?? 'other'
      if (work.threadId && work.virtualPath && (kind === 'ppt' || kind === 'pdf')) {
        const url = lginxApi.artifactUrl(work.threadId, work.virtualPath)
        window.open(url, '_blank', 'noopener,noreferrer')
        return
      }
      if (work.threadId && work.virtualPath) {
        const url = lginxApi.artifactUrl(work.threadId, work.virtualPath)
        try {
          const res = await fetch(url)
          if (!res.ok) throw new Error(await res.text())
          const text = await res.text()
          set((s) => {
            s.viewingArtifact = {
              projectId,
              threadId: work.threadId!,
              virtualPath: work.virtualPath!,
              title: work.title,
              kind: kind === 'html' || kind === 'markdown' ? kind : 'markdown',
              content: text,
              workId: work.id,
            }
          })
        } catch {
          /* 忽略；可后续 toast */
        }
        return
      }
      set((s) => {
        s.viewingArtifact = {
          projectId,
          threadId: work.threadId ?? '',
          virtualPath: '',
          title: work.title,
          kind: work.kind === 'html' ? 'html' : 'markdown',
          content: work.snippet,
          workId: work.id,
        }
      })
    },

    closeArtifactView: () => {
      set((s) => {
        s.viewingArtifact = null
      })
    },

    applyArtifactToProjectDocument: (projectId) => {
      const art = get().viewingArtifact
      if (!art || art.projectId !== projectId) return
      if (!get().projects[projectId]) return
      const block =
        art.virtualPath && art.title
          ? `\n\n---\n## 来自作品：${art.title}\n\n${art.content}\n`
          : `\n\n${art.content}\n`
      set((s) => {
        const proj = s.projects[projectId]
        if (!proj) return
        proj.documentMarkdown = (proj.documentMarkdown ?? '') + block
        proj.updatedAt = nowIso()
        s.viewingArtifact = null
      })
      get().persist()
    },
  }))
)
