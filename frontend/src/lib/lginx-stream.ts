import type { StreamToolCall } from '@/types/lginx'

export const SSE = {
  messageStart: 'message_start',
  interrupt: 'interrupt',
  contentDelta: 'content_delta',
  reasoningDelta: 'reasoning_delta',
  toolPreparing: 'tool_preparing',
  toolCalls: 'tool_calls',
  toolResultDelta: 'tool_result_delta',
  action: 'action',
  messageEnd: 'message_end',
  error: 'error',
  taskStarted: 'task_started',
  taskRunning: 'task_running',
  taskCompleted: 'task_completed',
  taskFailed: 'task_failed',
  taskTimedOut: 'task_timed_out',
} as const

/** Payload from subagent executor → StreamMessage bridge (Deer-shaped). */
export type SubagentTaskPayload = {
  task_id?: string
  thread_id?: string
  timestamp?: number
  kind?: string
  agent_name?: string
  description?: string
  subagent_type?: string
  result?: string
  error?: string
}

export function parseSubagentTaskPayload(data: unknown): SubagentTaskPayload | null {
  const o = asRecord(data)
  if (!o) return null
  const str = (k: string): string | undefined => {
    const v = o[k]
    return typeof v === 'string' ? v : undefined
  }
  const num = (k: string): number | undefined => {
    const v = o[k]
    return typeof v === 'number' && !Number.isNaN(v) ? v : undefined
  }
  return {
    task_id: str('task_id'),
    thread_id: str('thread_id'),
    timestamp: num('timestamp'),
    kind: str('kind'),
    agent_name: str('agent_name'),
    description: str('description'),
    subagent_type: str('subagent_type'),
    result: str('result'),
    error: str('error'),
  }
}

/** One line for inline assistant stream (Markdown-friendly). */
export function formatSubagentTaskLine(eventType: string, data: unknown): string {
  const p = parseSubagentTaskPayload(data)
  if (!p?.task_id) return ''
  const label = p.description?.trim() || p.agent_name?.trim() || 'subagent'
  const st = p.subagent_type ? ` (${p.subagent_type})` : ''
  switch (eventType) {
    case SSE.taskStarted:
      return `\n\n*[subagent start] ${label}${st} — \`${p.task_id}\`*\n`
    case SSE.taskRunning:
      return ''
    case SSE.taskCompleted: {
      const r = p.result?.trim()
      const snippet = r && r.length > 400 ? `${r.slice(0, 400)}…` : r
      return `\n\n*[subagent done] ${label} — \`${p.task_id}\`*${snippet ? `\n\n${snippet}` : ''}\n`
    }
    case SSE.taskFailed:
    case SSE.taskTimedOut:
      return `\n\n*[subagent ${eventType.replace('task_', '')}] ${label} — ${p.error || 'failed'}*\n`
    default:
      return ''
  }
}

export function parseToolResultDelta(data: unknown): { delta: string; toolName?: string } {
  if (data == null) return { delta: '' }
  if (typeof data === 'object' && data !== null) {
    const o = data as Record<string, unknown>
    const delta = typeof o.delta === 'string' ? o.delta : ''
    const toolName =
      typeof o.tool_name === 'string'
        ? o.tool_name
        : typeof o.toolName === 'string'
          ? o.toolName
          : undefined
    return { delta, toolName: toolName?.trim() || undefined }
  }
  if (typeof data === 'string') {
    try {
      return parseToolResultDelta(JSON.parse(data) as unknown)
    } catch {
      return { delta: '' }
    }
  }
  return { delta: '' }
}

export function parseContentDelta(data: unknown): string {
  if (data == null) return ''
  if (typeof data === 'object' && data !== null && 'delta' in data) {
    const v = (data as { delta?: unknown }).delta
    return typeof v === 'string' ? v : ''
  }
  if (typeof data === 'string') {
    try {
      const o = JSON.parse(data) as { delta?: string }
      return typeof o.delta === 'string' ? o.delta : ''
    } catch {
      return ''
    }
  }
  return ''
}

function asRecord(data: unknown): Record<string, unknown> | null {
  if (data != null && typeof data === 'object' && !Array.isArray(data)) {
    return data as Record<string, unknown>
  }
  return null
}

export type ResearchInterruptPayload = {
  thread_id?: string
  finish_reason?: string
  options?: Array<{ text?: string; value?: string }>
}

export function parseResearchInterrupt(data: unknown): ResearchInterruptPayload | null {
  const o = asRecord(data)
  if (!o) return null
  const thread_id = typeof o.thread_id === 'string' ? o.thread_id : undefined
  const finish_reason = typeof o.finish_reason === 'string' ? o.finish_reason : undefined
  let options: ResearchInterruptPayload['options']
  if (Array.isArray(o.options)) {
    options = o.options.map((item) => {
      const r = asRecord(item)
      if (!r) return {}
      return {
        text: typeof r.text === 'string' ? r.text : undefined,
        value: typeof r.value === 'string' ? r.value : undefined,
      }
    })
  }
  return { thread_id, finish_reason, options }
}

export function parseToolCallsPayload(data: unknown): {
  agent_name?: string
  tool_calls: StreamToolCall[]
} {
  const o = asRecord(data)
  if (!o) return { tool_calls: [] }
  const raw = o.tool_calls
  if (!Array.isArray(raw)) return { tool_calls: [] }
  const agent_name = typeof o.agent_name === 'string' ? o.agent_name : undefined
  return {
    agent_name,
    tool_calls: raw as StreamToolCall[],
  }
}
