import { useEffect, useState } from 'react'
import { lginxApi } from '@/services/lginxApi'
import type { Agent, CreateAgentRequest } from '@/types/lginx'
import { useAgentWorkspaceStore } from '@/stores/agentWorkspaceStore'
import { Button } from '@/components/ui/button'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { ScrollArea } from '@/components/ui/scroll-area'
import { cn } from '@/lib/utils'
import { Loader2, Plus, Bot, Sparkles } from 'lucide-react'
import { FatherBootstrapDialog } from '@/components/lginx/FatherBootstrapDialog'

export function AgentListPanel() {
  const [agents, setAgents] = useState<Agent[]>([])
  const [loading, setLoading] = useState(true)
  const [err, setErr] = useState<string | null>(null)
  const [createOpen, setCreateOpen] = useState(false)
  const [fatherOpen, setFatherOpen] = useState(false)
  const selectedAgentId = useAgentWorkspaceStore((s) => s.selectedAgentId)
  const setSelectedAgent = useAgentWorkspaceStore((s) => s.setSelectedAgent)

  const load = async () => {
    setErr(null)
    setLoading(true)
    try {
      const list = await lginxApi.listAgents()
      setAgents(Array.isArray(list) ? list : [])
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    void load()
  }, [])

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex flex-col gap-2 border-b border-border px-2 py-2">
        <Button size="sm" variant="default" className="h-8 w-full" onClick={() => setFatherOpen(true)}>
          <Sparkles className="h-4 w-4 mr-1" />
          Father 对话创建
        </Button>
        <div className="flex items-center gap-2">
          <Button size="sm" variant="outline" className="h-8 flex-1" onClick={() => setCreateOpen(true)}>
            <Plus className="h-4 w-4 mr-1" />
            表单新建
          </Button>
          <Button size="icon" variant="ghost" className="h-8 w-8 shrink-0" title="刷新" onClick={() => void load()}>
            {loading ? <Loader2 className="h-4 w-4 animate-spin" /> : <span className="text-xs">↻</span>}
          </Button>
        </div>
      </div>
      {err && (
        <div className="px-3 py-2 text-xs text-destructive break-words">{err}</div>
      )}
      <ScrollArea className="flex-1">
        <div className="p-2 space-y-1">
          {loading && agents.length === 0 ? (
            <div className="text-xs text-muted-foreground text-center py-8">加载中…</div>
          ) : agents.length === 0 ? (
            <div className="text-xs text-muted-foreground text-center py-8">暂无 Agent，点击新建</div>
          ) : (
            agents.map((a) => (
              <button
                key={a.id}
                type="button"
                onClick={() => setSelectedAgent(a.id, a.name)}
                className={cn(
                  'w-full flex items-center gap-2 rounded-md px-2 py-2 text-left text-sm transition-colors',
                  selectedAgentId === a.id
                    ? 'bg-primary/10 text-primary'
                    : 'hover:bg-muted text-foreground'
                )}
              >
                <Bot className="h-4 w-4 shrink-0 opacity-70" />
                <span className="truncate font-medium">{a.name}</span>
              </button>
            ))
          )}
        </div>
      </ScrollArea>
      <CreateAgentDialog
        open={createOpen}
        onOpenChange={setCreateOpen}
        onCreated={async (a) => {
          setCreateOpen(false)
          await load()
          setSelectedAgent(a.id)
        }}
      />
      <FatherBootstrapDialog
        open={fatherOpen}
        onOpenChange={(v) => {
          setFatherOpen(v)
          if (!v) void load()
        }}
      />
    </div>
  )
}

function CreateAgentDialog({
  open,
  onOpenChange,
  onCreated,
}: {
  open: boolean
  onOpenChange: (v: boolean) => void
  onCreated: (a: Agent) => void
}) {
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [systemPrompt, setSystemPrompt] = useState('')
  const [submitting, setSubmitting] = useState(false)

  const handleSubmit = async () => {
    if (!name.trim()) return
    setSubmitting(true)
    try {
      const req: CreateAgentRequest = {
        name: name.trim(),
        description: description.trim() || name.trim(),
        system_prompt: systemPrompt.trim() || undefined,
      }
      const a = await lginxApi.createAgent(req)
      setName('')
      setDescription('')
      setSystemPrompt('')
      onCreated(a)
    } catch {
      /* toast optional */
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>表单新建 Agent</DialogTitle>
        </DialogHeader>
        <div className="space-y-3 py-2">
          <div className="space-y-1">
            <Label htmlFor="ag-name">名称</Label>
            <Input
              id="ag-name"
              value={name}
              onChange={(e) => setName(e.target.value)}
              placeholder="必填"
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="ag-desc">描述</Label>
            <Textarea
              id="ag-desc"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="简要说明用途"
              rows={2}
            />
          </div>
          <div className="space-y-1">
            <Label htmlFor="ag-sys">系统提示（可选）</Label>
            <Textarea
              id="ag-sys"
              value={systemPrompt}
              onChange={(e) => setSystemPrompt(e.target.value)}
              placeholder="System prompt"
              rows={3}
            />
          </div>
        </div>
        <DialogFooter>
          <Button variant="outline" onClick={() => onOpenChange(false)}>
            取消
          </Button>
          <Button onClick={() => void handleSubmit()} disabled={submitting || !name.trim()}>
            {submitting && <Loader2 className="h-4 w-4 mr-2 animate-spin" />}
            创建
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
