import { useState } from 'react'
import { lginxApi } from '@/services/lginxApi'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import {
  Dialog,
  DialogContent,
  DialogHeader,
  DialogTitle,
  DialogDescription,
} from '@/components/ui/dialog'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { LginxMessageList } from '@/components/lginx-chat/LginxMessageList'
import { LginxChatInput } from '@/components/lginx-chat/LginxChatInput'
import { Loader2, Sparkles } from 'lucide-react'
import { cn } from '@/lib/utils'

const NAME_RE = /^[A-Za-z0-9_-]+$/

type Step = 'name' | 'chat'

interface FatherBootstrapDialogProps {
  open: boolean
  onOpenChange: (v: boolean) => void
}

export function FatherBootstrapDialog({ open, onOpenChange }: FatherBootstrapDialogProps) {
  const chatThreadId = useLginxChatStore((s) => s.currentThreadId)
  const [step, setStep] = useState<Step>('name')
  const [nameInput, setNameInput] = useState('')
  const [nameError, setNameError] = useState('')
  const [checking, setChecking] = useState(false)
  const [bootstrapName, setBootstrapName] = useState('')

  const reset = () => {
    setStep('name')
    setNameInput('')
    setNameError('')
    setBootstrapName('')
    useLginxChatStore.getState().setOutboundMessageMetadata(null)
  }

  const handleClose = (v: boolean) => {
    if (!v) reset()
    onOpenChange(v)
  }

  const handleConfirmName = async () => {
    const trimmed = nameInput.trim()
    if (!trimmed) return
    if (!NAME_RE.test(trimmed)) {
      setNameError('仅允许字母、数字、连字符与下划线')
      return
    }
    setNameError('')
    setChecking(true)
    try {
      const res = await lginxApi.checkAgentName(trimmed)
      if (!res.available) {
        setNameError('名称已被占用或无效')
        return
      }
    } catch (e) {
      setNameError(e instanceof Error ? e.message : '检查失败')
      return
    } finally {
      setChecking(false)
    }

    const father = await lginxApi.getFatherAgentInfo()
    setBootstrapName(trimmed)
    useLginxChatStore.getState().setOutboundMessageMetadata({
      bootstrap_agent_name: trimmed,
    })

    const t = await useLginxChatStore.getState().createThread({
      agent_id: father.id,
      bootstrap_agent_name: trimmed,
    })
    if (!t) {
      setNameError('创建会话失败')
      return
    }
    useLginxChatStore.getState().selectThread(t.id)
    await useLginxChatStore.getState().loadMessages(t.id)

    const opener = `请协助我创建名为「${trimmed}」的智能体。我们先讨论它的用途、风格与边界，确认后你再调用 setup_agent。`
    setStep('chat')
    await useLginxChatStore.getState().sendMessage(opener, { bootstrap_agent_name: trimmed })
  }

  const nameStep = (
    <div className="space-y-4 px-6 py-8">
      <div className="space-y-2">
        <Label htmlFor="fb-name">新 Agent 唯一名称</Label>
        <Input
          id="fb-name"
          autoFocus
          value={nameInput}
          onChange={(e) => {
            setNameInput(e.target.value)
            setNameError('')
          }}
          placeholder="例如 my-research-bot"
          className={cn(nameError && 'border-destructive')}
          onKeyDown={(e) => {
            if (e.key === 'Enter') void handleConfirmName()
          }}
        />
        {nameError ? <p className="text-sm text-destructive">{nameError}</p> : null}
      </div>
      <Button
        type="button"
        className="w-full"
        disabled={!nameInput.trim() || checking}
        onClick={() => void handleConfirmName()}
      >
        {checking ? <Loader2 className="mr-2 h-4 w-4 animate-spin" /> : null}
        开始对话
      </Button>
    </div>
  )

  const chatStep = (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
      <div className="shrink-0 border-b border-border px-4 py-2 text-xs text-muted-foreground">
        <span>bootstrap: </span>
        <span className="font-mono text-foreground">{bootstrapName}</span>
      </div>
      <div className="flex min-h-0 flex-1 flex-col overflow-hidden">
        <div className="min-h-0 flex-1 overflow-hidden">
          <LginxMessageList key={chatThreadId ?? 'none'} />
        </div>
        <LginxChatInput />
      </div>
    </div>
  )

  return (
    <Dialog open={open} onOpenChange={handleClose}>
      <DialogContent className="flex max-h-[720px] max-w-2xl flex-col gap-0 overflow-hidden p-0 sm:h-[85vh]">
        <DialogHeader className="shrink-0 border-b border-border px-6 pb-2 pt-6">
          <DialogTitle className="flex items-center gap-2">
            <Sparkles className="h-5 w-5 text-primary" />
            Father · 对话创建 Agent
          </DialogTitle>
          <DialogDescription>
            与 Deer 一致：先占名，再对话；由 Father 调用 setup_agent 写入 SOUL.md 与 config.yaml
          </DialogDescription>
        </DialogHeader>
        {step === 'name' ? nameStep : chatStep}
      </DialogContent>
    </Dialog>
  )
}
