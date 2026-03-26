import { useEffect, useRef, useState } from 'react'
import { useLginxChatStore } from '@/stores/useLginxChatStore'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { lginxApi } from '@/services/lginxApi'
import { FolderOpen, Paperclip, Send, X } from 'lucide-react'
import { cn } from '@/lib/utils'

type PendingFile = { name: string; virtualPath: string }

export function LginxChatInput() {
  const [content, setContent] = useState('')
  const [pendingFiles, setPendingFiles] = useState<PendingFile[]>([])
  const [uploading, setUploading] = useState(false)
  const [pickerOpen, setPickerOpen] = useState(false)
  const [serverFiles, setServerFiles] = useState<PendingFile[]>([])
  const fileRef = useRef<HTMLInputElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const { sendMessage, isLoading, currentThreadId } = useLginxChatStore()

  useEffect(() => {
    textareaRef.current?.focus()
  }, [currentThreadId])

  const loadServerUploads = async () => {
    if (!currentThreadId) return
    try {
      const res = await lginxApi.listThreadUploads(currentThreadId)
      const list = (res.files ?? []).map((f) => ({
        name: f.filename ?? 'file',
        virtualPath: f.virtual_path ?? '',
      }))
      setServerFiles(list.filter((x) => x.virtualPath))
    } catch {
      setServerFiles([])
    }
  }

  const onPickFiles = async (list: FileList | null) => {
    if (!list?.length || !currentThreadId) return
    setUploading(true)
    try {
      const res = (await lginxApi.uploadThreadFiles(
        currentThreadId,
        Array.from(list)
      )) as {
        files?: Array<{ filename?: string; virtual_path?: string }>
      }
      const added: PendingFile[] = []
      for (const f of res.files ?? []) {
        const vp = f.virtual_path?.trim()
        if (vp) added.push({ name: f.filename ?? 'file', virtualPath: vp })
      }
      if (added.length)
        setPendingFiles((p) => {
          const seen = new Set(p.map((x) => x.virtualPath))
          const next = [...p]
          for (const a of added) {
            if (!seen.has(a.virtualPath)) {
              seen.add(a.virtualPath)
              next.push(a)
            }
          }
          return next
        })
    } finally {
      setUploading(false)
      if (fileRef.current) fileRef.current.value = ''
    }
  }

  const handleSubmit = async (e?: React.FormEvent) => {
    e?.preventDefault()
    if (!content.trim() || isLoading || !currentThreadId) return
    const message = content
    const paths = pendingFiles.map((f) => f.virtualPath).filter(Boolean)
    setContent('')
    setPendingFiles([])
    await sendMessage(message, undefined, paths.length > 0 ? paths : undefined)
  }

  const handleKeyDown = (e: React.KeyboardEvent<HTMLTextAreaElement>) => {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault()
      void handleSubmit()
    }
  }

  const busy = isLoading || uploading

  return (
    <div className="border-t border-border/80 bg-background/95 backdrop-blur supports-[backdrop-filter]:bg-background/80">
      <div className="container max-w-3xl px-4 py-3">
        <input
          ref={fileRef}
          type="file"
          multiple
          className="hidden"
          disabled={busy || !currentThreadId}
          onChange={(e) => void onPickFiles(e.target.files)}
        />
        <form onSubmit={handleSubmit} className="flex flex-col gap-2">
          {pendingFiles.length > 0 ? (
            <div className="flex flex-wrap gap-1.5">
              {pendingFiles.map((f) => (
                <span
                  key={f.virtualPath}
                  className="inline-flex max-w-[200px] items-center gap-1 rounded-md border border-border/70 bg-muted/50 px-2 py-0.5 text-[11px] text-muted-foreground"
                >
                  <span className="truncate">{f.name}</span>
                  <button
                    type="button"
                    className="rounded p-0.5 hover:bg-muted"
                    onClick={() =>
                      setPendingFiles((p) => p.filter((x) => x.virtualPath !== f.virtualPath))
                    }
                    aria-label="移除"
                  >
                    <X className="h-3 w-3" />
                  </button>
                </span>
              ))}
            </div>
          ) : null}
          <div
            className={cn(
              'flex items-end gap-1 rounded-2xl border border-border/80 bg-muted/30 p-1.5 pl-3 shadow-inner',
              !currentThreadId && 'opacity-60'
            )}
          >
            <Textarea
              ref={textareaRef}
              value={content}
              onChange={(e) => setContent(e.target.value)}
              onKeyDown={handleKeyDown}
              placeholder={currentThreadId ? '输入你的问题…' : '先选择或创建会话'}
              className="min-h-[44px] max-h-[200px] flex-1 resize-none border-0 bg-transparent px-0 py-2.5 text-sm shadow-none focus-visible:ring-0 focus-visible:ring-offset-0"
              disabled={busy || !currentThreadId}
            />
            <div className="flex shrink-0 items-center gap-0.5 pb-1">
              <Button
                type="button"
                variant="ghost"
                size="icon"
                className="h-9 w-9 text-muted-foreground hover:text-foreground"
                disabled={busy || !currentThreadId}
                onClick={() => fileRef.current?.click()}
                title="上传文件"
              >
                <Paperclip className="h-4 w-4" />
              </Button>
              <Popover
                open={pickerOpen}
                onOpenChange={(o) => {
                  setPickerOpen(o)
                  if (o) void loadServerUploads()
                }}
              >
                <PopoverTrigger asChild>
                  <Button
                    type="button"
                    variant="ghost"
                    size="icon"
                    className="h-9 w-9 text-muted-foreground hover:text-foreground"
                    disabled={busy || !currentThreadId}
                    title="已上传文件"
                  >
                    <FolderOpen className="h-4 w-4" />
                  </Button>
                </PopoverTrigger>
                <PopoverContent align="end" className="w-80 p-0">
                  <div className="border-b px-3 py-2 text-xs font-medium text-muted-foreground">
                    本会话已上传
                  </div>
                  <ul className="max-h-52 overflow-auto p-1">
                    {serverFiles.length === 0 ? (
                      <li className="px-2 py-3 text-center text-xs text-muted-foreground">暂无文件</li>
                    ) : (
                      serverFiles.map((f) => (
                        <li key={f.virtualPath}>
                          <button
                            type="button"
                            className="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-xs hover:bg-muted"
                            onClick={() => {
                              setPendingFiles((p) => {
                                if (p.some((x) => x.virtualPath === f.virtualPath)) return p
                                return [...p, f]
                              })
                              setPickerOpen(false)
                            }}
                          >
                            <Paperclip className="h-3 w-3 shrink-0 opacity-50" />
                            <span className="truncate">{f.name}</span>
                          </button>
                        </li>
                      ))
                    )}
                  </ul>
                </PopoverContent>
              </Popover>
              <Button
                type="submit"
                size="icon"
                className="h-9 w-9 shrink-0 rounded-xl"
                disabled={!content.trim() || busy || !currentThreadId}
              >
                <Send className="h-4 w-4" />
                <span className="sr-only">发送</span>
              </Button>
            </div>
          </div>
        </form>
      </div>
    </div>
  )
}
