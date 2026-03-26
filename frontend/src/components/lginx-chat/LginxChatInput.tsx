import { useEffect, useRef, useState } from 'react'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Send } from 'lucide-react'

export function LginxChatInput() {
  const [content, setContent] = useState('')
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const { sendMessage, isLoading, currentThreadId } = useLginxChatStore()

  useEffect(() => {
    textareaRef.current?.focus()
  }, [currentThreadId])

  const handleSubmit = async (e?: React.FormEvent) => {
    e?.preventDefault()
    if (!content.trim() || isLoading || !currentThreadId) return
    const message = content
    setContent('')
    await sendMessage(message)
  }

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      void handleSubmit()
    }
  }

  return (
    <div className="border-t bg-background">
      <div className="container max-w-3xl px-4 py-4">
        <form onSubmit={handleSubmit} className="relative">
          <Textarea
            ref={textareaRef}
            value={content}
            onChange={(e) => setContent(e.target.value)}
            onKeyDown={handleKeyDown}
            placeholder="输入消息…"
            className="min-h-[60px] max-h-[200px] resize-none pr-12"
            disabled={isLoading || !currentThreadId}
          />
          <Button
            type="submit"
            size="icon"
            className="absolute right-2 bottom-2"
            disabled={!content.trim() || isLoading || !currentThreadId}
          >
            <Send className="h-4 w-4" />
            <span className="sr-only">发送</span>
          </Button>
        </form>
      </div>
    </div>
  )
}
