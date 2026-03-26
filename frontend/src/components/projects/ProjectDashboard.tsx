import { useMemo, useState } from 'react'
import {
  LayoutGrid,
  List,
  ArrowRight,
  Home,
  FileText,
  Flag,
  Archive,
  Plus,
} from 'lucide-react'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import { useProjectWorkspaceStore } from '@/stores/projectWorkspaceStore'
import { projectAccentBorder, projectAccentClass, formatRelativeTime } from './projectUi'
import { ToggleGroup, ToggleGroupItem } from '@/components/ui/toggle-group'
import { ProjectOverflowMenu } from './ProjectOverflowMenu'
import { ProjectRenameDeleteModals } from './ProjectRenameDeleteModals'

export function ProjectDashboard() {
  const projects = useProjectWorkspaceStore((s) => s.projects)
  const order = useProjectWorkspaceStore((s) => s.projectOrder)
  const filter = useProjectWorkspaceStore((s) => s.dashboardFilter)
  const setFilter = useProjectWorkspaceStore((s) => s.setDashboardFilter)
  const openProject = useProjectWorkspaceStore((s) => s.openProject)
  const createProject = useProjectWorkspaceStore((s) => s.createProject)

  const [renameTarget, setRenameTarget] = useState<{ id: string; title: string } | null>(null)
  const [deleteTarget, setDeleteTarget] = useState<{ id: string; title: string } | null>(null)

  const list = useMemo(() => {
    return order
      .map((id) => projects[id])
      .filter(Boolean)
      .filter((p) => (filter === 'archived' ? p.archived : !p.archived))
  }, [order, projects, filter])

  const recent = useMemo(() => {
    return [...list].sort((a, b) => b.updatedAt.localeCompare(a.updatedAt)).slice(0, 8)
  }, [list])

  return (
    <div className="flex h-full min-h-0 flex-col bg-muted/30">
      <ProjectRenameDeleteModals
        renameTarget={renameTarget}
        onRenameClose={() => setRenameTarget(null)}
        deleteTarget={deleteTarget}
        onDeleteClose={() => setDeleteTarget(null)}
      />

      <header className="flex shrink-0 flex-wrap items-center justify-between gap-3 border-b border-border bg-background/80 px-6 py-4 backdrop-blur-sm">
        <div className="flex flex-wrap items-center gap-4">
          <h1 className="text-2xl font-semibold tracking-tight">项目</h1>
          <div className="flex items-center gap-1 rounded-full border border-border bg-muted/40 p-1">
            <Button variant="ghost" size="sm" className="h-8 rounded-full gap-1.5 px-3 text-xs">
              <Home className="h-3.5 w-3.5" />
              首页
            </Button>
            <Button variant="ghost" size="sm" className="h-8 rounded-full gap-1.5 px-3 text-xs text-muted-foreground">
              <FileText className="h-3.5 w-3.5" />
              文档
            </Button>
          </div>
        </div>
        <Button
          variant="outline"
          size="sm"
          className="gap-2 rounded-xl shadow-sm"
          onClick={() => {
            createProject()
          }}
        >
          <Plus className="h-4 w-4" />
          空白项目
        </Button>
      </header>

      <ScrollArea className="flex-1">
        <div className="space-y-8 p-6 pb-12">
          <section>
            <div className="mb-3 flex items-center justify-between">
              <h2 className="text-sm font-medium text-muted-foreground">最近</h2>
              <Button variant="ghost" size="icon" className="h-8 w-8 rounded-full">
                <ArrowRight className="h-4 w-4" />
              </Button>
            </div>
            <div className="flex gap-3 overflow-x-auto pb-2">
              {recent.map((p) => (
                <div
                  key={p.id}
                  className={cn(
                    'relative flex min-w-[160px] max-w-[200px] flex-col rounded-2xl border bg-card p-3 text-left shadow-sm transition hover:shadow-md',
                    'border-l-4',
                    projectAccentBorder(p.accent)
                  )}
                >
                  <div className="absolute right-1 top-1 z-10">
                    <ProjectOverflowMenu
                      projectId={p.id}
                      title={p.title}
                      onRename={(id, title) => setRenameTarget({ id, title })}
                      onDelete={(id, title) => setDeleteTarget({ id, title })}
                    />
                  </div>
                  <button
                    type="button"
                    onClick={() => openProject(p.id)}
                    className="flex flex-1 flex-col text-left"
                  >
                    <div
                      className={cn(
                        'mb-2 h-14 rounded-xl bg-gradient-to-br opacity-90',
                        projectAccentClass(p.accent)
                      )}
                    />
                    <span className="line-clamp-2 text-sm font-medium leading-snug">{p.title}</span>
                    <span className="mt-1 text-xs text-muted-foreground">
                      {formatRelativeTime(p.updatedAt)}
                    </span>
                  </button>
                </div>
              ))}
              {recent.length === 0 ? (
                <p className="py-8 text-sm text-muted-foreground">暂无最近项目，点击「空白项目」开始</p>
              ) : null}
            </div>
          </section>

          <section className="space-y-4">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <ToggleGroup
                type="single"
                value={filter}
                onValueChange={(v) => {
                  if (v === 'active' || v === 'archived') setFilter(v)
                }}
                className="justify-start rounded-xl border border-border bg-background p-1"
              >
                <ToggleGroupItem value="active" className="gap-2 rounded-lg px-3 data-[state=on]:bg-card data-[state=on]:shadow-sm">
                  <Flag className="h-3.5 w-3.5" />
                  活跃中
                </ToggleGroupItem>
                <ToggleGroupItem value="archived" className="gap-2 rounded-lg px-3 data-[state=on]:bg-card data-[state=on]:shadow-sm">
                  <Archive className="h-3.5 w-3.5" />
                  已归档
                </ToggleGroupItem>
              </ToggleGroup>
              <div className="flex items-center gap-1 rounded-lg border border-border bg-background p-1">
                <Button variant="ghost" size="icon" className="h-8 w-8 rounded-md">
                  <LayoutGrid className="h-4 w-4 text-primary" />
                </Button>
                <Button variant="ghost" size="icon" className="h-8 w-8 rounded-md text-muted-foreground">
                  <List className="h-4 w-4" />
                </Button>
              </div>
            </div>

            <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-3">
              {list.map((p) => (
                <div
                  key={p.id}
                  className={cn(
                    'relative flex flex-col rounded-2xl border bg-card text-left shadow-sm transition hover:shadow-md',
                    'border-l-4',
                    projectAccentBorder(p.accent)
                  )}
                >
                  <div className="absolute right-2 top-2 z-10">
                    <ProjectOverflowMenu
                      projectId={p.id}
                      title={p.title}
                      onRename={(id, title) => setRenameTarget({ id, title })}
                      onDelete={(id, title) => setDeleteTarget({ id, title })}
                    />
                  </div>
                  <button
                    type="button"
                    onClick={() => openProject(p.id)}
                    className="flex flex-1 flex-col p-5 text-left"
                  >
                    <div className="mb-4 flex items-start gap-3">
                      <div
                        className={cn(
                          'flex h-12 w-12 shrink-0 items-center justify-center rounded-2xl bg-gradient-to-br text-lg text-white shadow-inner',
                          projectAccentClass(p.accent)
                        )}
                      >
                        {p.title.slice(0, 1)}
                      </div>
                      <div className="min-w-0 flex-1 pr-6">
                        <h3 className="truncate font-semibold">{p.title}</h3>
                        <p className="text-xs text-muted-foreground">
                          {formatRelativeTime(p.updatedAt)}
                        </p>
                      </div>
                    </div>
                    {p.description ? (
                      <p className="mb-4 line-clamp-2 text-sm text-muted-foreground">{p.description}</p>
                    ) : (
                      <p className="mb-4 line-clamp-2 text-sm text-muted-foreground">打开以编辑正文与对话</p>
                    )}
                    <div className="mt-auto flex gap-1">
                      {[p.sessions[0], p.uploads[0], p.works[0]].filter(Boolean).map((x, i) => (
                        <div
                          key={i}
                          className="h-10 flex-1 rounded-lg bg-muted/60"
                          title={'title' in x! ? (x as { title: string }).title : (x as { name: string }).name}
                        />
                      ))}
                    </div>
                  </button>
                </div>
              ))}
            </div>
            {list.length === 0 ? (
              <div className="rounded-2xl border border-dashed border-border bg-card/50 py-16 text-center text-sm text-muted-foreground">
                {filter === 'archived' ? '暂无已归档项目' : '还没有项目，点击右上角「空白项目」创建'}
              </div>
            ) : null}
          </section>
        </div>
      </ScrollArea>
    </div>
  )
}
