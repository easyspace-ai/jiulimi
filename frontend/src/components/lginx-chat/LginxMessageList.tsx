import { useEffect, useRef } from 'react'
import type { Message } from '@/types/lginx'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Card } from '@/components/ui/card'
import { Bot } from 'lucide-react'
import { LginxChatMessage } from './LginxChatMessage'

export function LginxMessageList() {
  const {
    currentThreadId,
    messages,
    isLoading,
    streamingAssistantText,
    streamingReasoningText,
    streamingTools,
    streamingToolOutput,
  } = useLginxChatStore()
  const scrollRef = useRef<HTMLDivElement>(null)

  const currentMessages = currentThreadId ? messages[currentThreadId] || [] : []
  const showStreamingBubble = Boolean(
    streamingAssistantText ||
      streamingReasoningText ||
      streamingTools.length > 0 ||
      streamingToolOutput
  )
  const showTypingPlaceholder = isLoading && !showStreamingBubble

  useEffect(() => {
    if (scrollRef.current) {
      scrollRef.current.scrollTop = scrollRef.current.scrollHeight
    }
  }, [
    currentMessages,
    isLoading,
    streamingAssistantText,
    streamingReasoningText,
    streamingTools,
    streamingToolOutput,
  ])

  if (!currentThreadId) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground text-sm">
        请选择或创建一个会话
      </div>
    )
  }

  if (currentMessages.length === 0 && !showStreamingBubble) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground text-sm">
        还没有消息，在下面输入开始对话
      </div>
    )
  }

  return (
    <ScrollArea className="h-full" ref={scrollRef}>
      <div className="container max-w-3xl px-4">
        {currentMessages.map((message: Message) => (
          <LginxChatMessage key={message.id} message={message} />
        ))}
        {showStreamingBubble && currentThreadId && (
          <LginxChatMessage
            key="__streaming__"
            message={{
              id: '__streaming__',
              thread_id: currentThreadId,
              role: 'assistant',
              content: streamingAssistantText,
              created_at: Math.floor(Date.now() / 1000),
            }}
            streaming
            reasoning={streamingReasoningText ? streamingReasoningText : undefined}
            toolRuns={streamingTools.length > 0 ? streamingTools : undefined}
            toolOutput={streamingToolOutput ? streamingToolOutput : undefined}
          />
        )}
        {showTypingPlaceholder && (
          <div className="flex w-full gap-4 py-4 justify-start">
            <div className="flex max-w-[80%] gap-3 flex-row">
              <div className="flex h-8 w-8 shrink-0 select-none items-center justify-center rounded-md border bg-primary text-primary-foreground">
                <Bot className="h-4 w-4" />
              </div>
              <Card className="px-4 py-3 bg-card">
                <div className="flex items-center gap-2">
                  <span className="h-2 w-2 animate-bounce rounded-full bg-muted-foreground" />
                  <span className="h-2 w-2 animate-bounce rounded-full bg-muted-foreground [animation-delay:.2s]" />
                  <span className="h-2 w-2 animate-bounce rounded-full bg-muted-foreground [animation-delay:.4s]" />
                </div>
              </Card>
            </div>
          </div>
        )}
      </div>
    </ScrollArea>
  )
}
