import { useEffect } from 'react'
import { useAppStore } from '@/stores'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { LginxMessageList } from './LginxMessageList'
import { LginxChatInput } from './LginxChatInput'
import { Button } from '@/components/ui/button'
import { MessageSquare } from 'lucide-react'

type StandaloneChatPanelProps = {
  /** 嵌入右侧栏时隐藏顶栏标题，避免与外层「项目对话」重复 */
  embedded?: boolean
}

/**
 * 独立「对话」模式：仅通用会话 + 聊天，不绑定 Agent（metadata 无 agent_id）。
 * Agent 配置与测试请使用 Activity 栏「Agent 管理」。
 */
export function StandaloneChatPanel({ embedded = false }: StandaloneChatPanelProps = {}) {
  const leftActivePanel = useAppStore((s) => s.leftActivePanel)
  const error = useLginxChatStore((s) => s.error)
  const clearError = useLginxChatStore((s) => s.clearError)
  const loadThreads = useLginxChatStore((s) => s.loadThreads)
  const loadMessages = useLginxChatStore((s) => s.loadMessages)
  const currentThreadId = useLginxChatStore((s) => s.currentThreadId)

  useEffect(() => {
    void loadThreads()
  }, [loadThreads])

  useEffect(() => {
    if (!currentThreadId) return
    void loadMessages(currentThreadId)
  }, [currentThreadId, loadMessages])

  /** 从 Agent 工作台切过来时，若当前选中的是 Agent 会话，避免误显示在「对话」里 */
  useEffect(() => {
    if (leftActivePanel !== 'chat') return
    const s = useLginxChatStore.getState()
    const cur = s.currentThreadId
    if (!cur) return
    const t = s.threads.find((x) => x.id === cur)
    if (t?.metadata?.agent_id) {
      s.selectThread(null)
    }
  }, [leftActivePanel])

  return (
    <div className="flex h-full min-h-0 flex-col bg-background">
      {embedded ? (
        <div className="flex h-8 shrink-0 items-center justify-end border-b border-border px-2">
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="h-7 text-xs"
            onClick={() => void loadThreads()}
          >
            同步会话
          </Button>
        </div>
      ) : (
        <div className="flex h-9 shrink-0 items-center justify-between border-b border-border px-4">
          <span className="flex items-center gap-2 text-sm font-medium text-muted-foreground">
            <MessageSquare className="h-4 w-4" />
            对话
          </span>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            className="text-xs"
            onClick={() => void loadThreads()}
          >
            同步会话
          </Button>
        </div>
      )}
      {error ? (
        <div className="flex items-center justify-between gap-2 border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-sm text-destructive">
          <span className="min-w-0 break-words">{error}</span>
          <Button type="button" variant="ghost" size="sm" className="shrink-0" onClick={() => clearError()}>
            关闭
          </Button>
        </div>
      ) : null}
      <div className="min-h-0 flex-1 overflow-hidden">
        <LginxMessageList key={currentThreadId ?? 'none'} />
      </div>
      <LginxChatInput />
    </div>
  )
}
