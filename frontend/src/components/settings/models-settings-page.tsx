import { useCallback, useEffect, useMemo, useState } from 'react'
import { Loader2, Plus, RefreshCw, Search, Trash2 } from 'lucide-react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Badge } from '@/components/ui/badge'
import { ScrollArea } from '@/components/ui/scroll-area'
import { Separator } from '@/components/ui/separator'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import { cn } from '@/lib/utils'
import { lginxApi } from '@/services/lginxApi'
import type {
  ModelProviderDetailResponse,
  ModelProviderSummary,
  ProviderModelEntry,
} from '@/types/lginx'
import { SettingsSection } from './settings-section'

export function ModelsSettingsPage() {
  const [providers, setProviders] = useState<ModelProviderSummary[]>([])
  const [selectedId, setSelectedId] = useState<string | null>(null)
  const [detail, setDetail] = useState<ModelProviderDetailResponse | null>(null)
  const [search, setSearch] = useState('')
  const [loadingList, setLoadingList] = useState(true)
  const [loadingDetail, setLoadingDetail] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const [nameEdit, setNameEdit] = useState('')
  const [baseUrlEdit, setBaseUrlEdit] = useState('')
  const [apiKeyDraft, setApiKeyDraft] = useState('')

  const [addOpen, setAddOpen] = useState(false)
  const [newName, setNewName] = useState('')
  const [newBase, setNewBase] = useState('https://ark.cn-beijing.volces.com/api/coding/v3')
  const [newKey, setNewKey] = useState('')

  const [addModelOpen, setAddModelOpen] = useState(false)
  const [newModelId, setNewModelId] = useState('')
  const [newModelLabel, setNewModelLabel] = useState('')
  /** Shown inside「添加模型」弹窗（顶层 error 会被遮罩挡住） */
  const [addModelError, setAddModelError] = useState<string | null>(null)

  const [busy, setBusy] = useState<string | null>(null)

  const openAddModelDialog = () => {
    setAddModelError(null)
    setNewModelId('')
    setNewModelLabel('')
    setAddModelOpen(true)
  }

  const filtered = useMemo(() => {
    const q = search.trim().toLowerCase()
    if (!q) return providers
    return providers.filter((p) => p.name.toLowerCase().includes(q) || p.base_url.toLowerCase().includes(q))
  }, [providers, search])

  const loadList = useCallback(async () => {
    setLoadingList(true)
    setError(null)
    try {
      const res = await lginxApi.listModelProviders()
      const list = res.providers ?? []
      setProviders(list)
      setSelectedId((cur) => {
        if (cur && list.some((p) => p.id === cur)) return cur
        return list[0]?.id ?? null
      })
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setProviders([])
      setSelectedId(null)
    } finally {
      setLoadingList(false)
    }
  }, [])

  const loadDetail = useCallback(async (id: string) => {
    setLoadingDetail(true)
    setError(null)
    try {
      const d = await lginxApi.getModelProvider(id)
      setDetail(d)
      setNameEdit(d.name)
      setBaseUrlEdit(d.base_url)
      setApiKeyDraft('')
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
      setDetail(null)
    } finally {
      setLoadingDetail(false)
    }
  }, [])

  useEffect(() => {
    void loadList()
  }, [loadList])

  useEffect(() => {
    if (selectedId) void loadDetail(selectedId)
    else setDetail(null)
  }, [selectedId, loadDetail])

  const onSaveProvider = async () => {
    if (!selectedId) return
    setBusy('save')
    setError(null)
    try {
      const body: { name?: string; base_url?: string; api_key?: string } = {
        name: nameEdit.trim(),
        base_url: baseUrlEdit.trim(),
      }
      if (apiKeyDraft.trim()) body.api_key = apiKeyDraft.trim()
      await lginxApi.patchModelProvider(selectedId, body)
      setApiKeyDraft('')
      await loadList()
      await loadDetail(selectedId)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(null)
    }
  }

  const onTest = async () => {
    if (!selectedId) return
    setBusy('test')
    setError(null)
    try {
      const r = await lginxApi.testModelProvider(selectedId)
      if (!r.ok) {
        setError(r.error || `连接失败 HTTP ${r.status ?? '—'}`)
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(null)
    }
  }

  const onImport = async () => {
    if (!selectedId) return
    setBusy('import')
    setError(null)
    try {
      await lginxApi.importProviderModels(selectedId)
      await loadList()
      await loadDetail(selectedId)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(null)
    }
  }

  const onDeleteProvider = async () => {
    if (!selectedId) return
    if (!window.confirm('确定删除该服务商及其下所有模型？')) return
    setBusy('del-p')
    setError(null)
    try {
      await lginxApi.deleteModelProvider(selectedId)
      setSelectedId(null)
      setDetail(null)
      await loadList()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(null)
    }
  }

  const onDeleteModel = async (m: ProviderModelEntry) => {
    if (!selectedId) return
    if (!window.confirm(`从列表移除模型「${m.display_name || m.model_id}」？`)) return
    setBusy(`del-m-${m.id}`)
    setError(null)
    try {
      await lginxApi.deleteProviderModel(selectedId, m.id)
      await loadList()
      await loadDetail(selectedId)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(null)
    }
  }

  const submitNewProvider = async () => {
    const n = newName.trim()
    const b = newBase.trim()
    const k = newKey.trim()
    if (!n || !b || !k) {
      setError('请填写名称、接口地址和 API 密钥')
      return
    }
    setBusy('add-p')
    setError(null)
    try {
      const p = await lginxApi.createModelProvider({ name: n, base_url: b, api_key: k })
      setAddOpen(false)
      setNewName('')
      setNewKey('')
      await loadList()
      setSelectedId(p.id)
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(null)
    }
  }

  const submitNewModel = async () => {
    if (!selectedId) {
      setAddModelError('请先选择一个服务商')
      return
    }
    const idPart = newModelId.trim()
    const labelPart = newModelLabel.trim()
    const mid = idPart || labelPart
    if (!mid) {
      setAddModelError('请填写「模型 ID」或「显示名称」（至少一项）')
      return
    }
    const displayName = labelPart || idPart || mid
    setBusy('add-m')
    setAddModelError(null)
    setError(null)
    try {
      await lginxApi.createProviderModel(selectedId, {
        model_id: mid,
        display_name: displayName,
      })
      setAddModelOpen(false)
      setNewModelId('')
      setNewModelLabel('')
      await loadList()
      await loadDetail(selectedId)
    } catch (e) {
      const msg = e instanceof Error ? e.message : String(e)
      setAddModelError(msg)
      setError(msg)
    } finally {
      setBusy(null)
    }
  }

  return (
    <SettingsSection
      title="模型管理"
      description="配置服务商与模型（对齐 Memoh 模型管理）；条目会进入 Deer GET /models，聊天时在请求 metadata 中传入 model = 下方「Deer 名」即可走对应密钥与端点。"
    >
      {error ? <p className="text-sm text-destructive mb-3">{error}</p> : null}

      <div className="flex min-h-[420px] gap-0 rounded-lg border bg-card overflow-hidden">
        <div className="flex w-[240px] shrink-0 flex-col border-r bg-muted/25">
          <div className="p-2 space-y-2 border-b bg-background/50">
            <div className="relative">
              <Search className="absolute left-2.5 top-2.5 h-4 w-4 text-muted-foreground" />
              <Input
                className="pl-8 h-9 text-sm"
                placeholder="搜索服务商…"
                value={search}
                onChange={(e) => setSearch(e.target.value)}
              />
            </div>
            <Button
              type="button"
              variant="outline"
              size="sm"
              className="w-full"
              onClick={() => void loadList()}
              disabled={loadingList}
            >
              {loadingList ? <Loader2 className="h-4 w-4 animate-spin" /> : <RefreshCw className="h-4 w-4" />}
              <span className="ml-2">刷新</span>
            </Button>
          </div>
          <ScrollArea className="flex-1">
            <ul className="p-1 space-y-0.5">
              {filtered.map((p) => {
                const active = p.id === selectedId
                return (
                  <li key={p.id}>
                    <button
                      type="button"
                      onClick={() => setSelectedId(p.id)}
                      className={cn(
                        'flex w-full flex-col items-start rounded-md px-3 py-2 text-left text-sm transition-colors',
                        active ? 'bg-muted font-medium' : 'hover:bg-muted/80 text-muted-foreground hover:text-foreground'
                      )}
                    >
                      <span className="truncate w-full">{p.name}</span>
                      <span className="text-[11px] opacity-70 truncate w-full">{p.model_count ?? 0} 个模型</span>
                    </button>
                  </li>
                )
              })}
              {filtered.length === 0 && !loadingList ? (
                <li className="px-3 py-6 text-xs text-muted-foreground text-center">暂无服务商，点击下方添加</li>
              ) : null}
            </ul>
          </ScrollArea>
          <div className="p-2 border-t">
            <Button type="button" className="w-full" size="sm" onClick={() => setAddOpen(true)}>
              <Plus className="h-4 w-4 mr-1" />
              添加
            </Button>
          </div>
        </div>

        <div className="flex-1 min-w-0 p-4 md:p-6 space-y-6">
          {!selectedId ? (
            <p className="text-sm text-muted-foreground">选择左侧服务商，或添加一个新服务商。</p>
          ) : loadingDetail ? (
            <div className="flex items-center gap-2 text-sm text-muted-foreground">
              <Loader2 className="h-4 w-4 animate-spin" />
              加载详情…
            </div>
          ) : detail ? (
            <>
              <div>
                <h3 className="text-lg font-semibold tracking-tight mb-4">{detail.name}</h3>
                <div className="grid gap-4 max-w-xl">
                  <div className="space-y-2">
                    <Label htmlFor="mp-name">名称</Label>
                    <Input id="mp-name" value={nameEdit} onChange={(e) => setNameEdit(e.target.value)} />
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="mp-key">API 密钥</Label>
                    <Input
                      id="mp-key"
                      type="password"
                      autoComplete="off"
                      placeholder={
                        detail.api_key_set ? '已保存 · 输入新密钥可替换' : '必填'
                      }
                      value={apiKeyDraft}
                      onChange={(e) => setApiKeyDraft(e.target.value)}
                    />
                    {detail.api_key_masked ? (
                      <p className="text-xs text-muted-foreground font-mono">{detail.api_key_masked}</p>
                    ) : null}
                  </div>
                  <div className="space-y-2">
                    <Label htmlFor="mp-base">接口地址</Label>
                    <Input id="mp-base" value={baseUrlEdit} onChange={(e) => setBaseUrlEdit(e.target.value)} />
                  </div>
                </div>
                <div className="flex flex-wrap items-center gap-2 mt-4">
                  <Button
                    type="button"
                    variant="outline"
                    size="sm"
                    disabled={!!busy}
                    onClick={() => void onTest()}
                  >
                    {busy === 'test' ? <Loader2 className="h-4 w-4 animate-spin" /> : <RefreshCw className="h-4 w-4" />}
                    <span className="ml-2">测试连接</span>
                  </Button>
                  <Button type="button" variant="ghost" size="icon" onClick={() => void onDeleteProvider()} disabled={!!busy}>
                    <Trash2 className="h-4 w-4 text-destructive" />
                  </Button>
                  <div className="flex-1" />
                  <Button type="button" size="sm" disabled={!!busy} onClick={() => void onSaveProvider()}>
                    {busy === 'save' ? <Loader2 className="h-4 w-4 animate-spin mr-2" /> : null}
                    保存修改
                  </Button>
                </div>
              </div>

              <Separator />

              <div>
                <div className="flex flex-wrap items-center gap-2 mb-3">
                  <h4 className="text-sm font-medium">模型</h4>
                  <div className="flex-1" />
                  <Button type="button" variant="outline" size="sm" disabled={!!busy} onClick={() => void onImport()}>
                    {busy === 'import' ? <Loader2 className="h-4 w-4 animate-spin mr-2" /> : null}
                    导入模型
                  </Button>
                  <Button type="button" size="sm" disabled={!!busy} onClick={openAddModelDialog}>
                    <Plus className="h-4 w-4 mr-1" />
                    添加模型
                  </Button>
                </div>
                <p className="text-xs text-muted-foreground mb-3">
                  导入模型会请求 OpenAI 兼容 <code className="text-[11px]">/v1/models</code>；若不兼容可手动添加。
                </p>
                <div className="space-y-2">
                  {(detail.models ?? []).map((m) => (
                    <div
                      key={m.id}
                      className="flex items-start gap-3 rounded-lg border bg-background/80 px-3 py-3"
                    >
                      <div className="min-w-0 flex-1">
                        <div className="font-medium text-sm">{m.display_name || m.model_id}</div>
                        <div className="flex flex-wrap gap-1 mt-1">
                          {(m.capabilities ?? ['chat']).map((c) => (
                            <Badge key={c} variant="secondary" className="text-[10px] font-normal">
                              {c}
                            </Badge>
                          ))}
                        </div>
                        <p className="text-[11px] text-muted-foreground font-mono mt-1 truncate" title={m.deer_model_name}>
                          Deer 名：{m.deer_model_name}
                        </p>
                      </div>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        className="shrink-0"
                        disabled={busy === `del-m-${m.id}`}
                        onClick={() => void onDeleteModel(m)}
                      >
                        {busy === `del-m-${m.id}` ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <Trash2 className="h-4 w-4 text-muted-foreground" />
                        )}
                      </Button>
                    </div>
                  ))}
                  {(detail.models ?? []).length === 0 ? (
                    <p className="text-sm text-muted-foreground">暂无模型，使用「导入」或「添加」。</p>
                  ) : null}
                </div>
              </div>
            </>
          ) : null}
        </div>
      </div>

      <Dialog open={addOpen} onOpenChange={setAddOpen}>
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>添加服务商</DialogTitle>
          </DialogHeader>
          <div className="grid gap-3 py-2">
            <div className="space-y-2">
              <Label>名称</Label>
              <Input value={newName} onChange={(e) => setNewName(e.target.value)} placeholder="例如：火山" />
            </div>
            <div className="space-y-2">
              <Label>接口地址</Label>
              <Input value={newBase} onChange={(e) => setNewBase(e.target.value)} />
            </div>
            <div className="space-y-2">
              <Label>API 密钥</Label>
              <Input type="password" value={newKey} onChange={(e) => setNewKey(e.target.value)} autoComplete="off" />
            </div>
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setAddOpen(false)}>
              取消
            </Button>
            <Button type="button" disabled={!!busy} onClick={() => void submitNewProvider()}>
              {busy === 'add-p' ? <Loader2 className="h-4 w-4 animate-spin mr-2" /> : null}
              创建
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <Dialog
        open={addModelOpen}
        onOpenChange={(open) => {
          setAddModelOpen(open)
          if (!open) setAddModelError(null)
        }}
      >
        <DialogContent className="sm:max-w-md">
          <DialogHeader>
            <DialogTitle>添加模型</DialogTitle>
          </DialogHeader>
          {addModelError ? (
            <p className="text-sm text-destructive" role="alert">
              {addModelError}
            </p>
          ) : null}
          <div className="grid gap-3 py-2">
            <div className="space-y-2">
              <Label htmlFor="add-model-id">模型 ID（API 里的 id）</Label>
              <Input
                id="add-model-id"
                value={newModelId}
                onChange={(e) => setNewModelId(e.target.value)}
                placeholder="例如：doubao-seed-2.0-code"
              />
              <p className="text-[11px] text-muted-foreground">可与下方二选一：只填「显示名称」时也会当作模型 ID。</p>
            </div>
            <div className="space-y-2">
              <Label htmlFor="add-model-label">显示名称（可选）</Label>
              <Input
                id="add-model-label"
                value={newModelLabel}
                onChange={(e) => setNewModelLabel(e.target.value)}
                placeholder="列表里展示的名称"
              />
            </div>
          </div>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setAddModelOpen(false)}>
              取消
            </Button>
            <Button type="button" disabled={!!busy} onClick={() => void submitNewModel()}>
              {busy === 'add-m' ? <Loader2 className="h-4 w-4 animate-spin mr-2" /> : null}
              添加
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </SettingsSection>
  )
}
