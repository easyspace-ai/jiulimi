import { useCallback, useEffect, useState } from 'react'
import { lginxApi } from '@/services/lginxApi'
import type { DeerModelInfo } from '@/types/deer-gateway'
import type { Agent, HarnessDefaults, ModelConfig } from '@/types/lginx'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Textarea } from '@/components/ui/textarea'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Switch } from '@/components/ui/switch'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Loader2, Save } from 'lucide-react'

interface AgentSettingsPanelProps {
  agentId: string
  agentName?: string
}

const LG_MANAGED_MODEL_PREFIX = 'lgx-'

export function AgentSettingsPanel({ agentId, agentName }: AgentSettingsPanelProps) {
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [err, setErr] = useState<string | null>(null)
  const [name, setName] = useState('')
  const [description, setDescription] = useState('')
  const [systemPrompt, setSystemPrompt] = useState('')
  const [model, setModel] = useState<ModelConfig>({
    provider: '',
    model_name: '',
    api_key: '',
    base_url: '',
    max_tokens: 0,
    temperature: 0.7,
  })
  const [toolNamesRaw, setToolNamesRaw] = useState('')
  const [tagsRaw, setTagsRaw] = useState('')
  const [apiKeyTouched, setApiKeyTouched] = useState(false)
  /** Deer preset: empty string = use explicit switches below */
  const [deerMode, setDeerMode] = useState('')
  const [thinkingEnabled, setThinkingEnabled] = useState(true)
  const [planMode, setPlanMode] = useState(false)
  const [subagentEnabled, setSubagentEnabled] = useState(true)
  const [maxConcurrent, setMaxConcurrent] = useState('3')
  const [reasoningEffort, setReasoningEffort] = useState('')
  const [modelMode, setModelMode] = useState<'managed' | 'custom'>('custom')
  const [managedDeerName, setManagedDeerName] = useState('')
  const [deerModels, setDeerModels] = useState<DeerModelInfo[]>([])
  const [deerModelsLoading, setDeerModelsLoading] = useState(false)
  const [deerModelsErr, setDeerModelsErr] = useState<string | null>(null)

  useEffect(() => {
    let cancelled = false
    setDeerModelsLoading(true)
    setDeerModelsErr(null)
    void lginxApi
      .listDeerModelsTyped()
      .then((r) => {
        if (!cancelled) setDeerModels(r.models ?? [])
      })
      .catch((e) => {
        if (!cancelled)
          setDeerModelsErr(e instanceof Error ? e.message : String(e))
      })
      .finally(() => {
        if (!cancelled) setDeerModelsLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  const load = useCallback(async () => {
    setErr(null)
    setLoading(true)
    try {
      const a: Agent = await lginxApi.getAgent(agentId)
      setName(a.name)
      setDescription(a.description ?? '')
      setSystemPrompt(a.system_prompt ?? '')
      const mc = a.model_config
      const mn = (mc?.model_name ?? '').trim()
      if (mn.startsWith(LG_MANAGED_MODEL_PREFIX)) {
        setModelMode('managed')
        setManagedDeerName(mn)
      } else {
        setModelMode('custom')
        setManagedDeerName('')
      }
      setModel({
        ...mc,
        api_key: mc?.api_key ?? '',
      })
      setToolNamesRaw((a.tool_names ?? []).join(', '))
      setTagsRaw((a.tags ?? []).join(', '))
      setApiKeyTouched(false)
      const hd: HarnessDefaults | undefined = a.harness_defaults
      setDeerMode((hd?.deer_mode ?? '').trim())
      setThinkingEnabled(hd?.thinking_enabled !== false)
      setPlanMode(hd?.is_plan_mode === true)
      setSubagentEnabled(hd?.subagent_enabled !== false)
      setMaxConcurrent(
        hd?.max_concurrent_subagents != null ? String(hd.max_concurrent_subagents) : '3'
      )
      setReasoningEffort(hd?.reasoning_effort?.trim() ?? '')
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setLoading(false)
    }
  }, [agentId])

  useEffect(() => {
    void load()
  }, [load])

  const handleSave = async () => {
    setSaving(true)
    setErr(null)
    try {
      if (modelMode === 'managed' && !managedDeerName.trim().startsWith(LG_MANAGED_MODEL_PREFIX)) {
        setErr('请从列表中选择一项已配置模型（Deer 名以 lgx- 开头），或改用「自定义 API」。')
        setSaving(false)
        return
      }
      const tool_names = toolNamesRaw
        .split(/[,，\n]/)
        .map((s) => s.trim())
        .filter(Boolean)
      const tags = tagsRaw
        .split(/[,，\n]/)
        .map((s) => s.trim())
        .filter(Boolean)
      let modelPayload: ModelConfig
      if (modelMode === 'managed') {
        modelPayload = {
          provider: '',
          base_url: '',
          api_key: '',
          model_name: managedDeerName.trim(),
          max_tokens: model.max_tokens,
          temperature: model.temperature,
        }
      } else {
        modelPayload = { ...model }
        if (!apiKeyTouched) {
          delete modelPayload.api_key
        }
      }
      const harness_defaults = buildHarnessDefaultsPayload(
        deerMode,
        thinkingEnabled,
        planMode,
        subagentEnabled,
        maxConcurrent,
        reasoningEffort
      )
      await lginxApi.updateAgent(agentId, {
        name: name.trim() || undefined,
        description: description.trim() || undefined,
        system_prompt: systemPrompt,
        model_config: modelPayload,
        tool_names,
        tags,
        harness_defaults,
      })
      await load()
    } catch (e) {
      setErr(e instanceof Error ? e.message : String(e))
    } finally {
      setSaving(false)
    }
  }

  if (loading) {
    return (
      <div className="flex h-full items-center justify-center text-muted-foreground">
        <Loader2 className="h-6 w-6 animate-spin" />
      </div>
    )
  }

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex shrink-0 items-center justify-between border-b border-border px-4 py-2">
        <span className="text-sm text-muted-foreground">
          Agent 设置{agentName ? ` · ${agentName}` : ''}
        </span>
        <Button size="sm" className="h-8" disabled={saving} onClick={() => void handleSave()}>
          {saving ? <Loader2 className="h-4 w-4 animate-spin" /> : <Save className="h-4 w-4 mr-1" />}
          保存
        </Button>
      </div>
      {err && (
        <div className="shrink-0 border-b border-destructive/30 bg-destructive/10 px-4 py-2 text-xs text-destructive">
          {err}
        </div>
      )}
      <ScrollArea className="flex-1">
        <div className="space-y-4 p-4 max-w-2xl">
          <div className="space-y-2">
            <Label>名称</Label>
            <Input value={name} onChange={(e) => setName(e.target.value)} />
          </div>
          <div className="space-y-2">
            <Label>描述</Label>
            <Input value={description} onChange={(e) => setDescription(e.target.value)} />
          </div>
          <div className="space-y-2">
            <Label>系统提示（与 SOUL.md 同步请在文件页编辑）</Label>
            <Textarea
              value={systemPrompt}
              onChange={(e) => setSystemPrompt(e.target.value)}
              rows={6}
              className="font-mono text-xs"
            />
          </div>
          <div className="space-y-3 rounded-lg border border-border/80 bg-muted/15 p-4">
            <div className="text-sm font-medium">模型</div>
            <p className="text-xs text-muted-foreground">
              推荐使用「模型管理」里已添加的条目：与全局设置里一致，密钥与端点由服务端解析，不在 Agent 里重复存储。
            </p>
            <div className="space-y-2">
              <Label>来源</Label>
              <Select
                value={modelMode}
                onValueChange={(v) => {
                  const m = v as 'managed' | 'custom'
                  setModelMode(m)
                  if (m === 'custom') {
                    setManagedDeerName('')
                    if ((model.model_name ?? '').trim().startsWith(LG_MANAGED_MODEL_PREFIX)) {
                      setModel({ ...model, model_name: '' })
                    }
                  } else {
                    const cur = (model.model_name ?? '').trim()
                    if (cur.startsWith(LG_MANAGED_MODEL_PREFIX)) {
                      setManagedDeerName(cur)
                    }
                  }
                }}
              >
                <SelectTrigger>
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="managed">从「设置 → 模型管理」选择</SelectItem>
                  <SelectItem value="custom">自定义 Provider / Base URL / API Key</SelectItem>
                </SelectContent>
              </Select>
            </div>
            {modelMode === 'managed' ? (
              <div className="space-y-2">
                <Label>已配置模型</Label>
                {deerModelsLoading ? (
                  <div className="flex items-center gap-2 text-xs text-muted-foreground">
                    <Loader2 className="h-4 w-4 animate-spin" />
                    加载模型列表…
                  </div>
                ) : null}
                {deerModelsErr ? (
                  <p className="text-xs text-destructive">{deerModelsErr}</p>
                ) : null}
                <Select
                  value={managedDeerName || '__pick__'}
                  onValueChange={(v) => setManagedDeerName(v === '__pick__' ? '' : v)}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="选择一项" />
                  </SelectTrigger>
                  <SelectContent className="max-h-72">
                    <SelectItem value="__pick__">（请选择）</SelectItem>
                    {deerModels
                      .filter((m) => (m.name ?? '').startsWith(LG_MANAGED_MODEL_PREFIX))
                      .map((m) => (
                        <SelectItem key={m.name} value={m.name}>
                          {(m.display_name || m.model || m.name) + ' · ' + m.name}
                        </SelectItem>
                      ))}
                  </SelectContent>
                </Select>
                <p className="text-xs text-muted-foreground">
                  列表来自 GET /api/models；仅显示 Deer 名以 lgx- 开头的托管条目（与模型管理页「Deer 名」一致）。
                </p>
              </div>
            ) : (
              <div className="grid grid-cols-2 gap-3">
                <div className="space-y-2">
                  <Label>Provider</Label>
                  <Input
                    value={model.provider}
                    onChange={(e) => setModel({ ...model, provider: e.target.value })}
                  />
                </div>
                <div className="space-y-2">
                  <Label>Model（供应商模型 id）</Label>
                  <Input
                    value={model.model_name}
                    onChange={(e) => setModel({ ...model, model_name: e.target.value })}
                  />
                </div>
                <div className="space-y-2 col-span-2">
                  <Label>API Key（仅在修改时填写；不触摸则保留服务端原值）</Label>
                  <Input
                    type="password"
                    autoComplete="off"
                    placeholder="留空且不编辑表示不更新密钥"
                    value={model.api_key}
                    onChange={(e) => {
                      setApiKeyTouched(true)
                      setModel({ ...model, api_key: e.target.value })
                    }}
                  />
                </div>
                <div className="space-y-2 col-span-2">
                  <Label>Base URL</Label>
                  <Input
                    value={model.base_url ?? ''}
                    onChange={(e) => setModel({ ...model, base_url: e.target.value })}
                  />
                </div>
              </div>
            )}
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <Label>max_tokens（可选）</Label>
                <Input
                  type="number"
                  value={model.max_tokens || ''}
                  onChange={(e) =>
                    setModel({
                      ...model,
                      max_tokens: parseInt(e.target.value, 10) || 0,
                    })
                  }
                />
              </div>
              <div className="space-y-2">
                <Label>temperature（可选）</Label>
                <Input
                  type="number"
                  step="0.05"
                  value={model.temperature ?? ''}
                  onChange={(e) =>
                    setModel({
                      ...model,
                      temperature: parseFloat(e.target.value) || 0,
                    })
                  }
                />
              </div>
            </div>
          </div>
          <div className="space-y-3 rounded-lg border border-border/80 bg-muted/20 p-4">
            <div className="text-sm font-medium">运行时默认（Deer）</div>
            <p className="text-xs text-muted-foreground">
              写入该 Agent 的数据库配置；对话时可被线程/消息 metadata（如 deer_mode）覆盖。快捷预设与下面的开关二选一：预设非空时优先生效前三项组合。
            </p>
            <div className="space-y-2">
              <Label>快捷预设 deer_mode</Label>
              <Select value={deerMode || '__none__'} onValueChange={(v) => setDeerMode(v === '__none__' ? '' : v)}>
                <SelectTrigger>
                  <SelectValue placeholder="不使用预设" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="__none__">不使用（用下方开关）</SelectItem>
                  <SelectItem value="flash">flash — 无思考 / 无计划 / 无子代理</SelectItem>
                  <SelectItem value="standard">standard — 思考，无计划，无子代理</SelectItem>
                  <SelectItem value="pro">pro — 思考 + 计划 + write_todos，无子代理</SelectItem>
                  <SelectItem value="ultra">ultra — 思考 + 计划 + 子代理 task</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div
              className={deerMode ? 'space-y-3 opacity-60 pointer-events-none' : 'space-y-3'}
            >
              <div className="flex items-center justify-between gap-3">
                <Label className="text-xs">扩展思考 thinking_enabled</Label>
                <Switch checked={thinkingEnabled} onCheckedChange={setThinkingEnabled} />
              </div>
              <div className="flex items-center justify-between gap-3">
                <Label className="text-xs">计划模式 is_plan_mode（write_todos）</Label>
                <Switch checked={planMode} onCheckedChange={setPlanMode} />
              </div>
              <div className="flex items-center justify-between gap-3">
                <Label className="text-xs">子代理 subagent_enabled（task）</Label>
                <Switch checked={subagentEnabled} onCheckedChange={setSubagentEnabled} />
              </div>
            </div>
            <div className="grid grid-cols-2 gap-3">
              <div className="space-y-2">
                <Label className="text-xs">并行子任务上限 max_concurrent_subagents (2–4)</Label>
                <Input
                  value={maxConcurrent}
                  onChange={(e) => setMaxConcurrent(e.target.value)}
                  inputMode="numeric"
                />
              </div>
              <div className="space-y-2">
                <Label className="text-xs">reasoning_effort（可选，随模型）</Label>
                <Select
                  value={reasoningEffort || '__empty__'}
                  onValueChange={(v) => setReasoningEffort(v === '__empty__' ? '' : v)}
                >
                  <SelectTrigger>
                    <SelectValue placeholder="默认" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="__empty__">（不指定）</SelectItem>
                    <SelectItem value="minimal">minimal</SelectItem>
                    <SelectItem value="low">low</SelectItem>
                    <SelectItem value="medium">medium</SelectItem>
                    <SelectItem value="high">high</SelectItem>
                  </SelectContent>
                </Select>
              </div>
            </div>
          </div>
          <div className="space-y-2">
            <Label>工具名（逗号分隔）</Label>
            <Input value={toolNamesRaw} onChange={(e) => setToolNamesRaw(e.target.value)} />
          </div>
          <div className="space-y-2">
            <Label>标签（逗号分隔）</Label>
            <Input value={tagsRaw} onChange={(e) => setTagsRaw(e.target.value)} />
          </div>
        </div>
      </ScrollArea>
    </div>
  )
}

function buildHarnessDefaultsPayload(
  deerMode: string,
  thinkingEnabled: boolean,
  planMode: boolean,
  subagentEnabled: boolean,
  maxConcurrentRaw: string,
  reasoningEffort: string
): HarnessDefaults {
  const dm = deerMode.trim()
  const hd: HarnessDefaults = {}
  if (dm) {
    hd.deer_mode = dm
  } else {
    hd.thinking_enabled = thinkingEnabled
    hd.is_plan_mode = planMode
    hd.subagent_enabled = subagentEnabled
  }
  const n = parseInt(maxConcurrentRaw.trim(), 10)
  if (!Number.isNaN(n) && n >= 2 && n <= 4) {
    hd.max_concurrent_subagents = n
  }
  const eff = reasoningEffort.trim()
  if (eff) {
    hd.reasoning_effort = eff
  }
  return hd
}
