import type { Message, StreamingToolRun } from '@/types/lginx'
import { lginxApi } from '@/services/lginxApi'
import { cn } from '@/lib/utils'
import { Card } from '@/components/ui/card'
import { Collapsible, CollapsibleContent, CollapsibleTrigger } from '@/components/ui/collapsible'
import {
  Bot,
  Brain,
  CheckCircle2,
  ChevronRight,
  Loader2,
  User,
} from 'lucide-react'

interface LginxChatMessageProps {
  message: Message
  streaming?: boolean
  reasoning?: string
  /** Structured tool cards (Memoh-style). */
  toolRuns?: StreamingToolRun[]
  /** Fallback when backend could not associate chunks with a tool */
  toolOutput?: string
}

function formatJsonArgs(raw?: string): string {
  if (raw == null || raw === '') return '—'
  try {
    const o = JSON.parse(raw) as unknown
    return JSON.stringify(o, null, 2)
  } catch {
    return raw
  }
}

function ToolRunCard({ run, streaming }: { run: StreamingToolRun; streaming?: boolean }) {
  const done =
    run.phase === 'completed' ||
    (!streaming && !!run.result && (run.phase === 'ready' || run.phase === 'running'))
  const inProgress = !done && (streaming || run.phase === 'preparing' || run.phase === 'running')

  return (
    <div className="rounded-xl border border-border/80 bg-muted/40 text-left shadow-sm">
      <div className="flex items-center justify-between gap-2 border-b border-border/60 px-3 py-2.5">
        <div className="flex min-w-0 items-center gap-2">
          {inProgress ? (
            <Loader2 className="h-4 w-4 shrink-0 animate-spin text-amber-500" />
          ) : (
            <CheckCircle2 className="h-4 w-4 shrink-0 text-emerald-500" />
          )}
          <span className="truncate font-mono text-xs font-medium text-foreground">{run.name}</span>
        </div>
        <span className="shrink-0 text-[11px] text-muted-foreground">
          {done ? '已完成' : inProgress ? '执行中…' : '准备中…'}
        </span>
      </div>
      <div className="divide-y divide-border/50">
        <Collapsible className="group/coll">
          <CollapsibleTrigger className="flex w-full items-center gap-1.5 px-3 py-2 text-xs text-muted-foreground hover:bg-muted/50">
            <ChevronRight className="h-3.5 w-3.5 shrink-0 transition-transform group-data-[state=open]/coll:rotate-90" />
            输入
          </CollapsibleTrigger>
          <CollapsibleContent>
            <pre className="max-h-48 overflow-auto px-3 pb-2 font-mono text-[11px] leading-relaxed text-muted-foreground">
              {formatJsonArgs(run.arguments)}
            </pre>
          </CollapsibleContent>
        </Collapsible>
        <Collapsible className="group/coll2" defaultOpen={!!run.result}>
          <CollapsibleTrigger className="flex w-full items-center gap-1.5 px-3 py-2 text-xs text-muted-foreground hover:bg-muted/50">
            <ChevronRight className="h-3.5 w-3.5 shrink-0 transition-transform group-data-[state=open]/coll2:rotate-90" />
            结果
          </CollapsibleTrigger>
          <CollapsibleContent>
            <pre className="max-h-56 overflow-auto whitespace-pre-wrap px-3 pb-3 font-mono text-[11px] leading-relaxed text-muted-foreground">
              {run.result || (inProgress ? '…' : '—')}
            </pre>
          </CollapsibleContent>
        </Collapsible>
      </div>
    </div>
  )
}

function ThinkingBlock({ text, streaming }: { text: string; streaming?: boolean }) {
  const label = streaming ? '思考中…' : '思考完成'
  return (
    <Collapsible
      className="mb-3 rounded-xl border border-border/60 bg-muted/25"
      defaultOpen
    >
      <CollapsibleTrigger className="flex w-full items-center gap-2 px-3 py-2.5 text-left text-xs font-medium text-muted-foreground hover:bg-muted/40 [&[data-state=open]>svg:first-child]:rotate-90">
        <ChevronRight className="h-4 w-4 shrink-0 text-muted-foreground transition-transform" />
        <Brain className="h-4 w-4 shrink-0 text-violet-500" />
        <span className="flex-1">{label}</span>
      </CollapsibleTrigger>
      <CollapsibleContent>
        <div className="border-t border-border/50 px-3 py-2 text-sm leading-relaxed text-muted-foreground/90">
          {text || (streaming ? '…' : '')}
        </div>
      </CollapsibleContent>
    </Collapsible>
  )
}

export function LginxChatMessage({
  message,
  streaming,
  reasoning,
  toolRuns,
  toolOutput,
}: LginxChatMessageProps) {
  const isUser = message.role === 'user'

  return (
    <div
      className={cn('flex w-full gap-3 py-4', isUser ? 'justify-end' : 'justify-start')}
    >
      <div
        className={cn(
          'flex max-w-[min(92%,720px)] gap-3',
          isUser ? 'flex-row-reverse' : 'flex-row'
        )}
      >
        <div
          className={cn(
            'flex h-8 w-8 shrink-0 select-none items-center justify-center rounded-lg border',
            isUser ? 'bg-background' : 'bg-primary text-primary-foreground'
          )}
        >
          {isUser ? <User className="h-4 w-4" /> : <Bot className="h-4 w-4" />}
        </div>
        <Card
          className={cn(
            'min-w-0 flex-1 border-border/80 px-4 py-3 shadow-sm',
            isUser ? 'bg-primary text-primary-foreground' : 'bg-card'
          )}
        >
          {!isUser && toolRuns && toolRuns.length > 0 ? (
            <div className="mb-3 space-y-2">
              {toolRuns.map((run, i) => (
                <ToolRunCard
                  key={run.id ?? `${run.name}-${i}`}
                  run={run}
                  streaming={streaming}
                />
              ))}
            </div>
          ) : null}
          {!isUser && toolOutput ? (
            <div className="mb-3 rounded-xl border border-border/60 bg-muted/30 px-3 py-2">
              <div className="mb-1 text-[11px] font-medium text-muted-foreground">工具输出</div>
              <pre className="max-h-44 overflow-auto whitespace-pre-wrap font-mono text-[11px] text-muted-foreground">
                {toolOutput}
              </pre>
            </div>
          ) : null}
          {!isUser && reasoning ? (
            <ThinkingBlock text={reasoning} streaming={streaming} />
          ) : null}
          {!isUser && message.files && message.files.length > 0 ? (
            <div className="mb-3 rounded-lg border border-border/70 bg-muted/20 px-3 py-2">
              <div className="mb-1.5 text-[11px] font-medium text-muted-foreground">交付 / 产物</div>
              <ul className="space-y-1 text-sm">
                {message.files.map((f) => {
                  const label = f.replace(/^mnt\/user-data\/outputs\//, 'outputs/')
                  const href = lginxApi.artifactUrl(message.thread_id, f)
                  return (
                    <li key={f} className="truncate">
                      <a
                        href={href}
                        target="_blank"
                        rel="noreferrer"
                        className="text-primary underline decoration-primary/40 underline-offset-2 hover:decoration-primary"
                      >
                        {label}
                      </a>
                    </li>
                  )
                })}
              </ul>
            </div>
          ) : null}
          <div
            className={cn(
              'whitespace-pre-wrap text-sm leading-relaxed',
              isUser ? '' : 'text-foreground'
            )}
          >
            {message.content}
            {streaming && (
              <span className="ml-0.5 inline-block h-4 w-0.5 animate-pulse bg-primary align-text-bottom" />
            )}
          </div>
        </Card>
      </div>
    </div>
  )
}
