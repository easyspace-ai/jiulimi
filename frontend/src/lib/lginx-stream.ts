import type { StreamToolCall } from '@/types/lginx'

export const SSE = {
  messageStart: 'message_start',
  contentDelta: 'content_delta',
  reasoningDelta: 'reasoning_delta',
  toolPreparing: 'tool_preparing',
  toolCalls: 'tool_calls',
  toolResultDelta: 'tool_result_delta',
  action: 'action',
  messageEnd: 'message_end',
  error: 'error',
} as const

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
