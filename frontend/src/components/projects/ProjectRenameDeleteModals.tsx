import { useEffect, useState } from 'react'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import {
  Dialog,
  DialogContent,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { useProjectWorkspaceStore } from '@/stores/projectWorkspaceStore'

export type ProjectManageTarget = { id: string; title: string }

type Props = {
  renameTarget: ProjectManageTarget | null
  onRenameClose: () => void
  deleteTarget: ProjectManageTarget | null
  onDeleteClose: () => void
}

export function ProjectRenameDeleteModals({
  renameTarget,
  onRenameClose,
  deleteTarget,
  onDeleteClose,
}: Props) {
  const updateProject = useProjectWorkspaceStore((s) => s.updateProject)
  const deleteProject = useProjectWorkspaceStore((s) => s.deleteProject)

  const [renameDraft, setRenameDraft] = useState('')

  useEffect(() => {
    if (renameTarget) setRenameDraft(renameTarget.title)
  }, [renameTarget])

  const confirmRename = () => {
    if (!renameTarget) return
    const t = renameDraft.trim() || '新建项目'
    updateProject(renameTarget.id, { title: t })
    onRenameClose()
  }

  const confirmDelete = () => {
    if (!deleteTarget) return
    deleteProject(deleteTarget.id)
    onDeleteClose()
  }

  return (
    <>
      <Dialog open={renameTarget !== null} onOpenChange={(o) => !o && onRenameClose()}>
        <DialogContent className="sm:max-w-md" onClick={(e) => e.stopPropagation()}>
          <DialogHeader>
            <DialogTitle>重命名项目</DialogTitle>
          </DialogHeader>
          <Input
            value={renameDraft}
            onChange={(e) => setRenameDraft(e.target.value)}
            placeholder="项目名称"
            className="mt-2"
            onKeyDown={(e) => {
              if (e.key === 'Enter') {
                e.preventDefault()
                confirmRename()
              }
            }}
          />
          <DialogFooter className="gap-2 sm:gap-0">
            <Button type="button" variant="outline" onClick={onRenameClose}>
              取消
            </Button>
            <Button type="button" onClick={confirmRename}>
              保存
            </Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>

      <AlertDialog open={deleteTarget !== null} onOpenChange={(o) => !o && onDeleteClose()}>
        <AlertDialogContent onClick={(e) => e.stopPropagation()}>
          <AlertDialogHeader>
            <AlertDialogTitle>删除项目？</AlertDialogTitle>
            <AlertDialogDescription>
              {deleteTarget
                ? `将删除「${deleteTarget.title}」及其会话、上传记录与作品列表。此操作无法撤销。`
                : ''}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>取消</AlertDialogCancel>
            <AlertDialogAction
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
              onClick={confirmDelete}
            >
              删除
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  )
}
