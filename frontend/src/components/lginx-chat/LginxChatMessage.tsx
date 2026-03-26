import type { Message, StreamingToolRow } from '@/types/lginx'
import { cn } from '@/lib/utils'
import { Card } from '@/components/ui/card'
import { Bot, User } from 'lucide-react'

interface LginxChatMessageProps {
  message: Message
  streaming?: boolean
  reasoning?: string
  tools?: StreamingToolRow[]
  toolOutput?: string
}

export function LginxChatMessage({
  message,
  streaming,
  reasoning,
  tools,
  toolOutput,
}: LginxChatMessageProps) {
  const isUser = message.role === 'user'

  return (
    <div
      className={cn(
        'flex w-full gap-4 py-4',
        isUser ? 'justify-end' : 'justify-start'
      )}
    >
      <div
        className={cn(
          'flex max-w-[80%] gap-3',
          isUser ? 'flex-row-reverse' : 'flex-row'
        )}
      >
        <div
          className={cn(
            'flex h-8 w-8 shrink-0 select-none items-center justify-center rounded-md border',
            isUser ? 'bg-background' : 'bg-primary text-primary-foreground'
          )}
        >
          {isUser ? <User className="h-4 w-4" /> : <Bot className="h-4 w-4" />}
        </div>
        <Card
          className={cn(
            'px-4 py-3',
            isUser ? 'bg-primary text-primary-foreground' : 'bg-card'
          )}
        >
          <div className="whitespace-pre-wrap text-sm">
            {message.content}
            {streaming && (
              <span className="ml-0.5 inline-block h-4 w-0.5 animate-pulse bg-primary align-text-bottom" />
            )}
          </div>
          {!isUser && (reasoning || tools?.length || toolOutput) ? (
            <div className="mt-3 space-y-2 border-t border-border pt-3">
              {reasoning ? (
                <details
                  className="rounded-md border bg-muted/30 px-3 py-2 text-xs"
                  open={streaming}
                >
                  <summary className="cursor-pointer select-none font-medium text-muted-foreground">
                    Reasoning
                  </summary>
                  <pre className="mt-2 max-h-56 overflow-auto whitespace-pre-wrap font-sans text-muted-foreground">
                    {reasoning}
                  </pre>
                </details>
              ) : null}
              {tools && tools.length > 0 ? (
                <div className="rounded-md border bg-muted/20 px-3 py-2 text-xs">
                  <div className="mb-1.5 font-medium text-muted-foreground">Tools</div>
                  <ul className="space-y-1.5">
                    {tools.map((t, i) => (
                      <li key={`${t.name}-${i}`} className="flex flex-col gap-0.5">
                        <span className="font-mono text-[11px] text-foreground">
                          {t.phase === 'preparing' ? (
                            <span className="text-amber-600 dark:text-amber-400">
                              {t.name} …
                            </span>
                          ) : (
                            t.name
                          )}
                        </span>
                        {t.arguments && t.phase === 'ready' ? (
                          <pre className="max-h-24 overflow-auto rounded bg-background/80 px-2 py-1 font-mono text-[10px] leading-relaxed text-muted-foreground">
                            {t.arguments}
                          </pre>
                        ) : null}
                      </li>
                    ))}
                  </ul>
                </div>
              ) : null}
              {toolOutput ? (
                <div className="rounded-md border bg-muted/20 px-3 py-2 text-xs">
                  <div className="mb-1 font-medium text-muted-foreground">Tool output</div>
                  <pre className="max-h-40 overflow-auto whitespace-pre-wrap font-mono text-[10px] leading-relaxed text-muted-foreground">
                    {toolOutput}
                  </pre>
                </div>
              ) : null}
            </div>
          ) : null}
        </Card>
      </div>
    </div>
  )
}
