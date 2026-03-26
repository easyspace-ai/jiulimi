import { useCallback, useEffect, useMemo, useState } from 'react'
import Editor from '@monaco-editor/react'
import { lginxApi } from '@/services/lginxApi'
import type { AgentBundleEntry } from '@/types/lginx'
import { Button } from '@/components/ui/button'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Input } from '@/components/ui/input'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { cn } from '@/lib/utils'
import {
  ChevronRight,
  FileText,
  Folder,
  FolderOpen,
  Loader2,
  Plus,
  Save,
  Trash2,
  Upload,
} from 'lucide-react'

interface AgentBundlePanelProps {
  agentId: string
  agentName?: string
}

interface TreeNode {
  name: string
  path: string
  isDir: boolean
  children: TreeNode[]
}

function buildTree(entries: AgentBundleEntry[]): TreeNode[] {
  const root: TreeNode = { name: '', path: '', isDir: true, children: [] }

  const sorted = [...entries].sort((a, b) => a.path.localeCompare(b.path))
  for (const e of sorted) {
    const parts = e.path.split('/').filter(Boolean)
    let cur = root
    let acc = ''
    for (let i = 0; i < parts.length; i++) {
      const part = parts[i]
      acc = acc ? `${acc}/${part}` : part
      const isLast = i === parts.length - 1
      const isDir = isLast ? e.is_dir : true
      let child = cur.children.find((c) => c.name === part)
      if (!child) {
        child = {
          name: part,
          path: acc,
          isDir,
          children: [],
        }
        cur.children.push(child)
      } else if (isLast) {
        child.isDir = e.is_dir
      }
      if (!isLast) {
        cur = child
      } else if (!e.is_dir) {
        break
      } else {
        cur = child
      }
    }
  }

  const sortNodes = (nodes: TreeNode[]) => {
    nodes.sort((a, b) => {
      if (a.isDir !== b.isDir) return a.isDir ? -1 : 1
      return a.name.localeCompare(b.name)
    })
    nodes.forEach((n) => sortNodes(n.children))
  }
  sortNodes(root.children)
  return root.children
}

function editorLang(path: string): string {
  const p = path.toLowerCase()
  if (p.endsWith('.md')) return 'markdown'
  if (p.endsWith('.yaml') || p.endsWith('.yml')) return 'yaml'
  if (p.endsWith('.json')) return 'json'
  return 'plaintext'
}

function TreeRow({
  node,
  depth,
  expanded,
  toggle,
  selectedPath,
  onSelect,
}: {
  node: TreeNode
  depth: number
  expanded: Set<string>
  toggle: (p: string) => void
  selectedPath: string | null
  onSelect: (path: string, isDir: boolean) => void
}) {
  const isOpen = expanded.has(node.path)
  const pad = depth * 12

  if (node.isDir) {
    return (
      <div>
        <button
          type="button"
          className={cn(
            'flex w-full items-center gap-1 rounded px-2 py-1 text-left text-xs transition-colors hover:bg-muted',
            selectedPath === node.path && 'bg-primary/10 text-primary'
          )}
          style={{ paddingLeft: pad + 8 }}
          onClick={() => {
            toggle(node.path)
            onSelect(node.path, true)
          }}
        >
          {isOpen ? (
            <ChevronRight className="h-3.5 w-3.5 shrink-0 rotate-90 opacity-70" />
          ) : (
            <ChevronRight className="h-3.5 w-3.5 shrink-0 opacity-70" />
          )}
          {isOpen ? (
            <FolderOpen className="h-3.5 w-3.5 shrink-0 text-amber-600/80" />
          ) : (
            <Folder className="h-3.5 w-3.5 shrink-0 text-amber-600/80" />
          )}
          <span className="truncate font-medium">{node.name}</span>
        </button>
        {isOpen &&
          node.children.map((ch) => (
            <TreeRow
              key={ch.path}
              node={ch}
              depth={depth + 1}
              expanded={expanded}
              toggle={toggle}
              selectedPath={selectedPath}
              onSelect={onSelect}
            />
          ))}
      </div>
    )
  }

  return (
    <button
      type="button"
      className={cn(
        'flex w-full items-center gap-1 rounded px-2 py-1 text-left text-xs transition-colors hover:bg-muted',
        selectedPath === node.path ? 'bg-primary/10 text-primary' : ''
      )}
      style={{ paddingLeft: pad + 24 }}
      onClick={() => onSelect(node.path, false)}
    >
      <FileText className="h-3.5 w-3.5 shrink-0 opacity-70" />
      <span className="truncate font-mono">{node.name}</span>
    </button>
  )
}

export function AgentBundlePanel({ agentId, agentName }: AgentBundlePanelProps) {
  const [entries, setEntries] = useState<AgentBundleEntry[]>([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState<string | null>(null)
  const [selectedPath, setSelectedPath] = useState<string | null>(null)
  const [selectedIsDir, setSelectedIsDir] = useState(false)
  const [editor, setEditor] = useState('')
  const [saving, setSaving] = useState(false)
  const [dirty, setDirty] = useState(false)
  const [expanded, setExpanded] = useState<Set<string>>(() => new Set())
  const [mkdirOpen, setMkdirOpen] = useState(false)
  const [mkdirName, setMkdirName] = useState('')
  const [newFileOpen, setNewFileOpen] = useState(false)
  const [newFileName, setNewFileName] = useState('')

  const loadList = useCallback(async () => {
    setErr(null)
    setLoading(true)
    try {
      const res = await lginxApi.listAgentBundleFiles(agentId)
      const list = Array.isArray(res.entries) ? res.entries : []
      setEntries(list)
      setSelectedPath((prev) => {
        if (prev && list.some((e) => e.path === prev && !e.is_dir)) return prev
        const soul = list.find((f) => !f.is_dir && f.path.toLowerCase() === 'soul.md')
        const firstFile = list.find((f) => !f.is_dir)
        return soul?.path ?? firstFile?.path ?? null
      })
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [agentId])

  useEffect(() => {
    void loadList()
  }, [loadList])

  useEffect(() => {
    if (!selectedPath || selectedIsDir) {
      setEditor('')
      setDirty(false)
      return
    }
    let cancelled = false
    const run = async () => {
      try {
        const text = await lginxApi.getAgentBundleFile(agentId, selectedPath)
        if (!cancelled) {
          setEditor(text)
          setDirty(false)
        }
      } catch (e) {
        if (!cancelled) setErr(e instanceof Error ? e.message : String(e))
      }
    }
    void run()
    return () => {
      cancelled = true
    }
  }, [agentId, selectedPath, selectedIsDir])

  const tree = useMemo(() => buildTree(entries), [entries])

  const toggle = (p: string) => {
    setExpanded((prev) => {
      const next = new Set(prev)
      if (next.has(p)) next.delete(p)
      else next.add(p)
      return next
    })
  }

  useEffect(() => {
    setExpanded((prev) => {
      const next = new Set(prev)
      for (const e of entries.filter((x) => x.is_dir)) {
        next.add(e.path)
      }
      return next
    })
  }, [entries])

  const onSelectPath = (path: string, isDir: boolean) => {
    setSelectedPath(path)
    setSelectedIsDir(isDir)
  }

  const handleSave = async () => {
    if (!selectedPath || selectedIsDir) return
    setSaving(true)
    setErr(null)
    try {
      await lginxApi.putAgentBundleFile(agentId, selectedPath, editor)
      setDirty(false)
      await loadList()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setSaving(false)
    }
  }

  const relPath = (base: string, name: string) => (base ? `${base}/${name}` : name)

  const doMkdir = async () => {
    const name = mkdirName.trim()
    if (!name) return
    const base = selectedIsDir && selectedPath ? selectedPath : ''
    const path = relPath(base, name).replace(/^\/+/, '')
    setErr(null)
    try {
      await lginxApi.createAgentBundleDirectory(agentId, path)
      setMkdirOpen(false)
      setMkdirName('')
      await loadList()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const doNewFile = async () => {
    const name = newFileName.trim()
    if (!name) return
    const base = selectedIsDir && selectedPath ? selectedPath : ''
    const path = relPath(base, name).replace(/^\/+/, '')
    setErr(null)
    try {
      await lginxApi.createAgentBundleFile(agentId, path, '')
      setNewFileOpen(false)
      setNewFileName('')
      setSelectedIsDir(false)
      setSelectedPath(path)
      await loadList()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const handleDelete = async () => {
    if (!selectedPath) return
    if (!confirm(`删除「${selectedPath}」？`)) return
    setErr(null)
    try {
      await lginxApi.deleteAgentBundlePath(agentId, selectedPath)
      setSelectedPath(null)
      setSelectedIsDir(false)
      await loadList()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    }
  }

  const onUploadInput = async (e: React.ChangeEvent<HTMLInputElement>) => {
    const files = e.target.files
    if (!files?.length) return
    const base = selectedIsDir && selectedPath ? selectedPath : ''
    setErr(null)
    try {
      for (const f of Array.from(files)) {
        const text = await f.text()
        const path = relPath(base, f.name).replace(/^\/+/, '')
        await lginxApi.createAgentBundleFile(agentId, path, text)
      }
      await loadList()
    } catch (err) {
      setErr(err instanceof Error ? err.message : String(err))
    }
    e.target.value = ''
  }

  return (
    <div className="flex h-full min-h-0 flex-col bg-background">
      <div className="flex shrink-0 flex-wrap items-center gap-2 border-b border-border px-3 py-2">
        <span className="text-sm text-muted-foreground mr-auto">
          Agent 文件{agentName ? ` · ${agentName}` : ''}
        </span>
        <Button
          size="sm"
          variant="outline"
          className="h-8"
          onClick={() => setMkdirOpen(true)}
        >
          <Folder className="h-3.5 w-3.5 mr-1" />
          新建文件夹
        </Button>
        <Button
          size="sm"
          variant="outline"
          className="h-8"
          onClick={() => setNewFileOpen(true)}
        >
          <Plus className="h-3.5 w-3.5 mr-1" />
          新建文件
        </Button>
        <Button size="sm" variant="outline" className="h-8" asChild>
          <label className="cursor-pointer flex items-center">
            <Upload className="h-3.5 w-3.5 mr-1" />
            上传
            <input type="file" multiple className="hidden" onChange={onUploadInput} />
          </label>
        </Button>
        <Button
          size="sm"
          variant="ghost"
          className="h-8 text-destructive"
          disabled={!selectedPath}
          onClick={() => void handleDelete()}
        >
          <Trash2 className="h-3.5 w-3.5 mr-1" />
          删除
        </Button>
      </div>
      {err && (
        <div className="shrink-0 px-4 py-2 text-xs text-destructive break-words border-b border-border">
          {err}
        </div>
      )}
      <div className="flex min-h-0 flex-1">
        <ScrollArea className="w-52 shrink-0 border-r border-border">
          <div className="p-2">
            {loading ? (
              <div className="text-xs text-muted-foreground p-2 flex items-center gap-2">
                <Loader2 className="h-4 w-4 animate-spin" /> 加载…
              </div>
            ) : tree.length === 0 ? (
              <div className="text-xs text-muted-foreground p-2">暂无文件</div>
            ) : (
              tree.map((n) => (
                <TreeRow
                  key={n.path}
                  node={n}
                  depth={0}
                  expanded={expanded}
                  toggle={toggle}
                  selectedPath={selectedPath}
                  onSelect={onSelectPath}
                />
              ))
            )}
          </div>
        </ScrollArea>
        <div className="flex min-h-0 min-w-0 flex-1 flex-col">
          <div className="flex items-center justify-between gap-2 border-b border-border px-2 py-1.5 shrink-0">
            <span className="text-xs font-mono text-muted-foreground truncate">
              {selectedPath && !selectedIsDir ? selectedPath : selectedIsDir ? `${selectedPath}/` : '—'}
            </span>
            {selectedPath && !selectedIsDir && (
              <Button
                size="sm"
                variant="secondary"
                className="h-7"
                disabled={saving || !dirty}
                onClick={() => void handleSave()}
              >
                {saving ? <Loader2 className="h-3.5 w-3.5 animate-spin" /> : <Save className="h-3.5 w-3.5 mr-1" />}
                保存
              </Button>
            )}
          </div>
          {selectedPath && !selectedIsDir ? (
            <div className="flex min-h-[420px] flex-1 flex-col">
              <Editor
                height="420px"
                language={editorLang(selectedPath)}
                value={editor}
                onChange={(v) => {
                  setEditor(v ?? '')
                  setDirty(true)
                }}
                theme="vs-dark"
                options={{
                  minimap: { enabled: false },
                  fontSize: 13,
                  wordWrap: 'on',
                  scrollBeyondLastLine: false,
                }}
              />
            </div>
          ) : (
            <div className="flex flex-1 items-center justify-center text-sm text-muted-foreground p-4">
              选择文件进行编辑，或选择文件夹后新建/上传。
            </div>
          )}
        </div>
      </div>

      <Dialog open={mkdirOpen} onOpenChange={setMkdirOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>新建文件夹</DialogTitle>
          </DialogHeader>
          <Input
            placeholder="文件夹名（可含子路径，如 memory）"
            value={mkdirName}
            onChange={(e) => setMkdirName(e.target.value)}
          />
          <DialogFooter>
            <Button variant="outline" onClick={() => setMkdirOpen(false)}>
              取消
            </Button>
            <Button onClick={() => void doMkdir()}>创建</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog open={newFileOpen} onOpenChange={setNewFileOpen}>
        <DialogContent>
          <DialogHeader>
            <DialogTitle>新建文件</DialogTitle>
          </DialogHeader>
          <Input
            placeholder="文件名，如 NOTES.md"
            value={newFileName}
            onChange={(e) => setNewFileName(e.target.value)}
          />
          <DialogFooter>
            <Button variant="outline" onClick={() => setNewFileOpen(false)}>
              取消
            </Button>
            <Button onClick={() => void doNewFile()}>创建</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </div>
  )
}
