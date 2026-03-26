import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { ArrowLeft, Eye, Edit, Save, X, FileInput } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { cn } from '@/lib/utils'
import { useAppStore } from '@/stores'
import { useProjectWorkspaceStore } from '@/stores/projectWorkspaceStore'

type Props = {
  projectId: string
}

export function ProjectDocumentEditor({ projectId }: Props) {
  const project = useProjectWorkspaceStore((s) => s.projects[projectId])
  const viewingArtifact = useProjectWorkspaceStore((s) => s.viewingArtifact)
  const updateDocument = useProjectWorkspaceStore((s) => s.updateDocument)
  const openProject = useProjectWorkspaceStore((s) => s.openProject)
  const closeArtifactView = useProjectWorkspaceStore((s) => s.closeArtifactView)
  const applyArtifactToProjectDocument = useProjectWorkspaceStore((s) => s.applyArtifactToProjectDocument)
  const updateProjectWork = useProjectWorkspaceStore((s) => s.updateProjectWork)

  const [local, setLocal] = useState(project?.documentMarkdown ?? '')
  const [artifactTitle, setArtifactTitle] = useState('')
  const [preview, setPreview] = useState(false)
  const dirtyRef = useRef(false)

  const isArtifactView = viewingArtifact?.projectId === projectId

  useEffect(() => {
    if (!isArtifactView) setPreview(false)
  }, [isArtifactView])

  useEffect(() => {
    if (isArtifactView && viewingArtifact?.kind === 'html') {
      setPreview(true)
    }
  }, [isArtifactView, viewingArtifact?.kind, viewingArtifact?.virtualPath])

  useEffect(() => {
    if (!project) return
    if (isArtifactView && viewingArtifact) {
      setLocal(viewingArtifact.content)
      setArtifactTitle(viewingArtifact.title)
      dirtyRef.current = false
      return
    }
    if (!dirtyRef.current) {
      setLocal(project.documentMarkdown)
    }
  }, [
    project,
    project?.documentMarkdown,
    isArtifactView,
    viewingArtifact?.content,
    viewingArtifact?.title,
    viewingArtifact?.workId,
    viewingArtifact?.virtualPath,
  ])

  /** 进入项目工作台时自动展开右侧对话栏（YouMind 类三栏） */
  useEffect(() => {
    if (!projectId) return
    const s = useAppStore.getState()
    if (!s.rightSidebarVisible) {
      s.toggleRightSidebar()
    }
  }, [projectId])

  const onChange = useCallback((v: string) => {
    dirtyRef.current = true
    setLocal(v)
  }, [])

  const save = useCallback(() => {
    if (isArtifactView) return
    updateDocument(projectId, local)
    dirtyRef.current = false
  }, [projectId, local, updateDocument, isArtifactView])

  const saveArtifactToWork = useCallback(() => {
    if (!isArtifactView || !viewingArtifact?.workId) return
    const tit = artifactTitle.trim() || '未命名作品'
    const manual = !viewingArtifact.virtualPath
    if (manual) {
      updateProjectWork(projectId, viewingArtifact.workId, { title: tit, snippet: local })
    } else {
      updateProjectWork(projectId, viewingArtifact.workId, { title: tit })
    }
    dirtyRef.current = false
  }, [
    isArtifactView,
    viewingArtifact?.workId,
    viewingArtifact?.virtualPath,
    artifactTitle,
    local,
    projectId,
    updateProjectWork,
  ])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.ctrlKey || e.metaKey) && e.key === 's') {
        e.preventDefault()
        if (isArtifactView && viewingArtifact?.workId) {
          saveArtifactToWork()
          return
        }
        if (isArtifactView) return
        save()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [save, saveArtifactToWork, isArtifactView, viewingArtifact?.workId])

  const rendered = useMemo(() => {
    const lines = local.split('\n')
    return lines.map((line, index) => {
      if (line.startsWith('# ')) {
        return <h1 key={index} className="mb-2 text-2xl font-bold">{line.slice(2)}</h1>
      }
      if (line.startsWith('## ')) {
        return <h2 key={index} className="mb-2 mt-4 text-xl font-semibold">{line.slice(3)}</h2>
      }
      if (line.startsWith('### ')) {
        return <h3 key={index} className="mb-2 mt-3 text-lg font-medium">{line.slice(4)}</h3>
      }
      if (line.trim() === '') {
        return <div key={index} className="h-2" />
      }
      return (
        <p key={index} className="mb-2 text-sm leading-relaxed">
          {line}
        </p>
      )
    })
  }, [local])

  const htmlPreview = useMemo(() => {
    if (!isArtifactView || viewingArtifact?.kind !== 'html') return null
    return (
      <iframe
        title={viewingArtifact.title}
        sandbox="allow-same-origin"
        srcDoc={local}
        className="h-full min-h-[400px] w-full flex-1 rounded-lg border border-border bg-white"
      />
    )
  }, [isArtifactView, viewingArtifact?.kind, viewingArtifact?.title, local])

  if (!project) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        项目不存在或已删除
      </div>
    )
  }

  return (
    <div
      className={cn(
        'flex h-full min-h-0 flex-col',
        'bg-gradient-to-b from-violet-500/[0.12] via-fuchsia-500/[0.06] to-background'
      )}
    >
      <div className="flex h-11 shrink-0 items-center justify-between border-b border-border/60 bg-background/50 px-3 backdrop-blur-sm">
        <div className="flex min-w-0 items-center gap-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="h-8 shrink-0 gap-1 px-2"
            onClick={() => openProject(null)}
          >
            <ArrowLeft className="h-4 w-4" />
            项目
          </Button>
          {isArtifactView && viewingArtifact ? (
            <span className="flex min-w-0 flex-1 items-center gap-2 text-sm font-medium">
              <FileInput className="h-4 w-4 shrink-0 text-violet-600" />
              {viewingArtifact.workId ? (
                <Input
                  value={artifactTitle}
                  onChange={(e) => {
                    dirtyRef.current = true
                    setArtifactTitle(e.target.value)
                  }}
                  placeholder="作品标题"
                  className="h-8 min-w-0 max-w-md flex-1 text-sm font-medium"
                  aria-label="作品标题"
                />
              ) : (
                <span className="truncate">作品 · {viewingArtifact.title}</span>
              )}
              <span className="shrink-0 rounded bg-primary/15 px-1.5 py-0.5 text-[10px] uppercase text-primary">
                {viewingArtifact.kind}
              </span>
            </span>
          ) : (
            <span className="truncate text-sm font-medium">{project.title}</span>
          )}
        </div>
        <div className="flex items-center gap-1">
          {isArtifactView ? (
            <>
              {viewingArtifact?.workId ? (
                <Button
                  type="button"
                  variant="ghost"
                  size="sm"
                  className="h-8 gap-1 px-2"
                  onClick={() => saveArtifactToWork()}
                  title={viewingArtifact.virtualPath ? '保存标题（内容请在并入正文或使用源文件）' : '保存标题与正文到作品列表'}
                >
                  <Save className="h-3.5 w-3.5" />
                  <span className="text-xs">保存</span>
                </Button>
              ) : null}
              <Button
                type="button"
                variant="outline"
                size="sm"
                className="h-8 gap-1 px-2 text-xs"
                onClick={() => applyArtifactToProjectDocument(projectId)}
              >
                并入项目正文
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="h-8 gap-1 px-2"
                onClick={() => closeArtifactView()}
              >
                <X className="h-3.5 w-3.5" />
                关闭
              </Button>
            </>
          ) : (
            <>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="h-8 gap-1 px-2"
                onClick={() => setPreview((p) => !p)}
              >
                {preview ? <Edit className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
                <span className="text-xs">{preview ? '编辑' : '预览'}</span>
              </Button>
              <Button
                type="button"
                variant="ghost"
                size="sm"
                className="h-8 gap-1 px-2"
                onClick={() => save()}
              >
                <Save className="h-3.5 w-3.5" />
                <span className="text-xs">保存</span>
              </Button>
            </>
          )}
        </div>
      </div>

      <div className="min-h-0 flex-1 overflow-hidden px-4 py-3">
        <div className="mx-auto flex h-full max-w-3xl flex-col overflow-hidden rounded-2xl border border-border/40 bg-card/80 shadow-sm backdrop-blur-md">
          {isArtifactView && viewingArtifact?.kind === 'html' && preview && htmlPreview ? (
            <div className="min-h-0 flex-1 overflow-hidden p-4">{htmlPreview}</div>
          ) : preview && !isArtifactView ? (
            <div className="min-h-0 flex-1 overflow-y-auto p-6 prose prose-sm max-w-none dark:prose-invert">
              {rendered}
            </div>
          ) : (
            <Textarea
              value={local}
              onChange={(e) => onChange(e.target.value)}
              placeholder={
                isArtifactView
                  ? '会话产物内容（可编辑后并入项目正文）…'
                  : '在此编写 Markdown 正文…'
              }
              className="min-h-0 flex-1 resize-none rounded-2xl border-0 bg-transparent p-6 text-sm leading-relaxed focus-visible:ring-0"
              spellCheck={false}
            />
          )}
        </div>
      </div>
      {isArtifactView && viewingArtifact?.kind === 'html' ? (
        <div className="flex shrink-0 justify-center border-t border-border/50 py-2">
          <Button type="button" variant="ghost" size="sm" className="text-xs" onClick={() => setPreview((p) => !p)}>
            {preview ? '查看源码' : '预览 HTML'}
          </Button>
        </div>
      ) : null}
    </div>
  )
}
