/** Project workspace types shared by UI store and gateway API. */

export type ProjectSession = {
  id: string
  title: string
  updatedAt: string
  /** 绑定的 Lginx 聊天线程 id */
  threadId?: string
}

export type ProjectUpload = {
  id: string
  name: string
  addedAt: string
  /** 存储路径或虚拟路径（与库表 lgx_project_uploads.path 对齐） */
  path?: string
}

/** GET /v1/projects/:id/uploads 返回行（与后端 models.ProjectUploadIndex JSON 对齐） */
export type ProjectUploadIndexRow = {
  project_id: string
  id: string
  name: string
  path?: string
  added_at?: string
}

/** GET /v1/projects/:id/works */
export type ProjectWorkIndexRow = {
  project_id: string
  id: string
  title: string
  virtual_path?: string
  thread_id?: string
  kind?: string
  snippet?: string
  source_message_id?: string
  created_at?: string
}

export type ProjectWorkKind = 'markdown' | 'html' | 'ppt' | 'pdf' | 'other'

export type ProjectWork = {
  id: string
  title: string
  snippet: string
  createdAt: string
  /** 产生该作品的会话线程 */
  threadId?: string
  /** Deer 侧 artifact 虚拟路径（如 mnt/user-data/uploads/xxx.html） */
  virtualPath?: string
  kind?: ProjectWorkKind
  sourceMessageId?: string
}

export type ProjectRecord = {
  id: string
  title: string
  description: string
  archived: boolean
  updatedAt: string
  createdAt: string
  accent: 'violet' | 'teal' | 'amber' | 'rose' | 'sky'
  documentMarkdown: string
  sessions: ProjectSession[]
  uploads: ProjectUpload[]
  works: ProjectWork[]
}

export type ProjectsWorkspaceSnapshot = {
  projects: Record<string, ProjectRecord>
  projectOrder: string[]
}

/** 中间栏临时预览会话产物；本地作品带 workId 时可保存回 projects.works */
export type ViewingProjectArtifact = {
  projectId: string
  threadId: string
  virtualPath: string
  title: string
  kind: ProjectWorkKind
  content: string
  /** 对应 ProjectWork.id，用于区分同文案的不同条目、并写回列表 */
  workId?: string
}
