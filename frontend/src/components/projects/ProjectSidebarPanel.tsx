import { useEffect, useCallback, useState } from 'react'
import { MessageSquare, Upload, Sparkles, Plus, Search, PenLine } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { Input } from '@/components/ui/input'
import { cn } from '@/lib/utils'
import { useProjectWorkspaceStore } from '@/stores/projectWorkspaceStore'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import type { ProjectSession } from '@/types/projects'
import { formatRelativeTime } from './projectUi'
import { ProjectOverflowMenu } from './ProjectOverflowMenu'
import { ProjectRenameDeleteModals } from './ProjectRenameDeleteModals'

export function ProjectSidebarPanel() {
  const activeId = useProjectWorkspaceStore((s) => s.activeProjectId)
  const projects = useProjectWorkspaceStore((s) => s.projects)
  const order = useProjectWorkspaceStore((s) => s.projectOrder)
  const openProject = useProjectWorkspaceStore((s) => s.openProject)
  const createProject = useProjectWorkspaceStore((s) => s.createProject)
  const tab = useProjectWorkspaceStore((s) => s.projectSidebarTab)
  const setTab = useProjectWorkspaceStore((s) => s.setProjectSidebarTab)
  const addSession = useProjectWorkspaceStore((s) => s.addSession)
  const setSessionThreadId = useProjectWorkspaceStore((s) => s.setSessionThreadId)
  const addUpload = useProjectWorkspaceStore((s) => s.addUpload)
  const addWork = useProjectWorkspaceStore((s) => s.addWork)
  const openArtifactInEditor = useProjectWorkspaceStore((s) => s.openArtifactInEditor)

  const currentThreadId = useLginxChatStore((s) => s.currentThreadId)
  const chatThreads = useLginxChatStore((s) => s.threads)
  const createThread = useLginxChatStore((s) => s.createThread)
  const selectThread = useLginxChatStore((s) => s.selectThread)
  const loadMessages = useLginxChatStore((s) => s.loadMessages)
  const loadThreads = useLginxChatStore((s) => s.loadThreads)
  const isLoading = useLginxChatStore((s) => s.isLoading)

  const [renameTarget, setRenameTarget] = useState<{ id: string; title: string } | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<{ id: string; title: string } | null>(null)

  const project = activeId ? projects[activeId] : null

  /** 拉取线程列表，便于侧栏显示 harness 写入的 metadata.title */
  useEffect(() => {
    if (!project) return
    void loadThreads(undefined, { silent: true })
  }, [project?.id, loadThreads])

  /** 进入项目时，若当前线程不属于本项目，则选中首个已绑定线程或清空 */
  useEffect(() => {
    if (!project) return
    const cur = useLginxChatStore.getState().currentThreadId
    const belongs = Boolean(cur && project.sessions.some((s) => s.threadId === cur))
    if (belongs) {
      void useLginxChatStore.getState().loadMessages(cur!)
      return
    }
    const first = project.sessions.find((s) => s.threadId)
    if (first?.threadId) {
      selectThread(first.threadId)
      void loadMessages(first.threadId)
    } else {
      selectThread(null)
    }
  }, [project?.id, selectThread, loadMessages])

  const ensureThreadForSession = useCallback(
    async (projId: string, sess: ProjectSession) => {
      if (sess.threadId) {
        selectThread(sess.threadId)
        void loadMessages(sess.threadId)
        return
      }
      const t = await createThread({
        title: sess.title,
        project_id: projId,
        session_id: sess.id,
      })
      if (t) {
        setSessionThreadId(projId, sess.id, t.id)
        void loadMessages(t.id)
      }
    },
    [createThread, loadMessages, selectThread, setSessionThreadId]
  )

  const onNewSession = useCallback(async () => {
    if (!project) return
    const n = project.sessions.length + 1
    const title = `会话 ${n}`
    const sid = addSession(project.id, title)
    const t = await createThread({
      title,
      project_id: project.id,
      session_id: sid,
    })
    if (t) {
      setSessionThreadId(project.id, sid, t.id)
      void loadMessages(t.id)
    }
  }, [addSession, createThread, loadMessages, project, setSessionThreadId])

  if (!activeId || !project) {
    const recent = order.map((id) => projects[id]).filter(Boolean).slice(0, 12)
    return (
      <div className="flex h-full flex-col">
        <ProjectRenameDeleteModals
          renameTarget={renameTarget}
          onRenameClose={() => setRenameTarget(null)}
          deleteTarget={deleteTarget}
          onDeleteClose={() => setDeleteTarget(null)}
        />
        <div className="border-b border-border px-3 py-3">
          <p className="mb-2 text-xs text-muted-foreground">在项目主页可管理全部卡片；此处快速进入最近项目。</p>
          <Button className="w-full gap-2 rounded-xl" size="sm" onClick={() => createProject()}>
            <Plus className="h-4 w-4" />
            新建项目
          </Button>
        </div>
        <ScrollArea className="flex-1">
          <div className="space-y-0.5 p-2">
            {recent.map((p) => (
              <div
                key={p.id}
                className="group flex w-full items-stretch gap-0 rounded-lg hover:bg-muted/80"
              >
                <button
                  type="button"
                  onClick={() => openProject(p.id)}
                  className="flex min-w-0 flex-1 flex-col px-2 py-2 text-left text-sm"
                >
                  <span className="truncate font-medium">{p.title}</span>
                  <span className="text-xs text-muted-foreground">{formatRelativeTime(p.updatedAt)}</span>
                </button>
                <div className="flex shrink-0 items-start pt-1">
                  <ProjectOverflowMenu
                    projectId={p.id}
                    title={p.title}
                    onRename={(id, title) => setRenameTarget({ id, title })}
                    onDelete={(id, title) => setDeleteTarget({ id, title })}
                  />
                </div>
              </div>
            ))}
          </div>
        </ScrollArea>
      </div>
    )
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex items-center gap-1 border-b border-border px-2 py-2">
        <div className="relative flex-1">
          <Search className="absolute left-2 top-1/2 h-3.5 w-3.5 -translate-y-1/2 text-muted-foreground" />
          <Input
            placeholder="搜索…"
            className="h-8 pl-8 text-xs"
            readOnly
            title="即将支持"
          />
        </div>
        <Button variant="ghost" size="icon" className="h-8 w-8 shrink-0" title="新建">
          <PenLine className="h-4 w-4" />
        </Button>
      </div>

      <Tabs
        value={tab}
        onValueChange={(v) => {
          if (v === 'sessions' || v === 'uploads' || v === 'works') setTab(v)
        }}
        className="flex min-h-0 flex-1 flex-col gap-0"
      >
        <TabsList className="mx-2 mt-2 grid h-9 w-auto grid-cols-3 rounded-xl bg-muted/50 p-1">
          <TabsTrigger value="sessions" className="gap-1 rounded-lg px-1 text-[10px] sm:text-xs">
            <MessageSquare className="h-3.5 w-3.5 shrink-0" />
            会话
          </TabsTrigger>
          <TabsTrigger value="uploads" className="gap-1 rounded-lg px-1 text-[10px] sm:text-xs">
            <Upload className="h-3.5 w-3.5 shrink-0" />
            上传
          </TabsTrigger>
          <TabsTrigger value="works" className="gap-1 rounded-lg px-1 text-[10px] sm:text-xs">
            <Sparkles className="h-3.5 w-3.5 shrink-0" />
            作品
          </TabsTrigger>
        </TabsList>

        <TabsContent value="sessions" className="m-0 min-h-0 flex-1 data-[state=inactive]:hidden">
          <div className="flex flex-1 flex-col px-2 pb-2 pt-1">
            <Button
              variant="outline"
              size="sm"
              className="mb-2 h-8 w-full gap-1 rounded-lg text-xs"
              disabled={isLoading}
              onClick={() => void onNewSession()}
            >
              <Plus className="h-3.5 w-3.5" />
              新会话
            </Button>
            <ScrollArea className="h-[calc(100vh-220px)]">
              <div className="space-y-1 pr-1">
                {project.sessions.map((sess) => {
                  const active = Boolean(sess.threadId && sess.threadId === currentThreadId)
                  const threadTitle =
                    sess.threadId &&
                    chatThreads.find((x) => x.id === sess.threadId)?.metadata?.title?.trim()
                  const rowTitle = threadTitle || sess.title
                  return (
                    <button
                      key={sess.id}
                      type="button"
                      onClick={() => void ensureThreadForSession(project.id, sess)}
                      className={cn(
                        'flex w-full flex-col rounded-lg border px-2 py-2 text-left text-sm transition-colors',
                        active
                          ? 'border-primary/40 bg-primary/10 font-medium text-foreground'
                          : 'border-transparent hover:border-border hover:bg-muted/50'
                      )}
                    >
                      <span className="line-clamp-2 leading-snug">{rowTitle}</span>
                      <span className="text-[10px] text-muted-foreground">
                        {formatRelativeTime(sess.updatedAt)}
                      </span>
                    </button>
                  )
                })}
              </div>
            </ScrollArea>
          </div>
        </TabsContent>

        <TabsContent value="uploads" className="m-0 min-h-0 flex-1 data-[state=inactive]:hidden">
          <div className="flex flex-1 flex-col px-2 pb-2 pt-1">
            <Button
              variant="outline"
              size="sm"
              className="mb-2 h-8 w-full gap-1 rounded-lg text-xs"
              onClick={() =>
                addUpload(project.id, `素材-${new Date().toLocaleTimeString()}`)
              }
            >
              <Plus className="h-3.5 w-3.5" />
              记录上传项
            </Button>
            <ScrollArea className="h-[calc(100vh-220px)]">
              <div className="space-y-1 pr-1">
                {project.uploads.length === 0 ? (
                  <p className="px-2 py-6 text-center text-xs text-muted-foreground">
                    暂无上传清单，可先记录文件名或稍后对接云存储
                  </p>
                ) : (
                  project.uploads.map((u) => (
                    <div
                      key={u.id}
                      className="rounded-lg border border-border/60 bg-background/50 px-2 py-2 text-sm"
                    >
                      <div className="truncate font-medium">{u.name}</div>
                      <div className="text-[10px] text-muted-foreground">
                        {formatRelativeTime(u.addedAt)}
                      </div>
                    </div>
                  ))
                )}
              </div>
            </ScrollArea>
          </div>
        </TabsContent>

        <TabsContent value="works" className="m-0 min-h-0 flex-1 data-[state=inactive]:hidden">
          <div className="flex flex-1 flex-col px-2 pb-2 pt-1">
            <Button
              variant="outline"
              size="sm"
              className="mb-2 h-8 w-full gap-1 rounded-lg text-xs"
              onClick={() => {
                const wid = addWork(project.id, '未命名作品', '由对话生成的摘要或节选…')
                const w = useProjectWorkspaceStore.getState().projects[project.id]?.works.find((x) => x.id === wid)
                if (w) void openArtifactInEditor(project.id, w)
              }}
            >
              <Plus className="h-3.5 w-3.5" />
              手动添加作品
            </Button>
            <ScrollArea className="h-[calc(100vh-220px)]">
              <div className="space-y-1 pr-1">
                {project.works.length === 0 ? (
                  <p className="px-2 py-6 text-center text-xs text-muted-foreground">
                    对话产出的文案、摘要等可汇总在这里
                  </p>
                ) : (
                  project.works.map((w) => (
                    <button
                      key={w.id}
                      type="button"
                      onClick={() => void openArtifactInEditor(project.id, w)}
                      className="w-full rounded-lg border border-border/60 bg-background/50 px-2 py-2 text-left transition-colors hover:border-primary/30 hover:bg-primary/5"
                    >
                      <div className="flex items-start justify-between gap-2">
                        <span className="text-sm font-medium leading-snug">{w.title}</span>
                        {w.kind ? (
                          <span className="shrink-0 rounded bg-muted px-1.5 py-0.5 text-[10px] uppercase text-muted-foreground">
                            {w.kind}
                          </span>
                        ) : null}
                      </div>
                      <p className="mt-1 line-clamp-2 text-xs text-muted-foreground">{w.snippet}</p>
                      <div className="mt-1 text-[10px] text-muted-foreground">
                        {formatRelativeTime(w.createdAt)}
                      </div>
                    </button>
                  ))
                )}
              </div>
            </ScrollArea>
          </div>
        </TabsContent>
      </Tabs>
    </div>
  )
}
