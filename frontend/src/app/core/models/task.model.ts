import { ProjectPriority } from './project.model';

export type TaskStatus = 'TODO' | 'IN_PROGRESS' | 'IN_REVIEW' | 'COMPLETED';

export interface TaskItem {
  id: string;
  organization_id: string;
  project_id: string;
  project_name?: string;
  title: string;
  description?: string;
  assignee_id?: string | null;
  assignee_name?: string;
  created_by_id: string;
  created_by_name?: string;
  priority: ProjectPriority;
  status: TaskStatus;
  due_date?: string | null;
  is_overdue: boolean;
  comment_count: number;
  attachment_count: number;
  created_at: string;
  updated_at: string;
}

export interface CreateTaskRequest {
  project_id: string;
  title: string;
  description?: string;
  assignee_id?: string | null;
  priority: ProjectPriority;
  status: TaskStatus;
  due_date?: string | null;
}

export interface UpdateTaskRequest {
  title: string;
  description?: string;
  assignee_id?: string | null;
  priority: ProjectPriority;
  status: TaskStatus;
  due_date?: string | null;
}

export interface TaskComment {
  id: string;
  task_id: string;
  author_id: string;
  author_name?: string;
  author_email?: string;
  content: string;
  created_at: string;
  updated_at: string;
}

export interface TaskAttachment {
  id: string;
  task_id: string;
  uploaded_by_id: string;
  uploader_name?: string;
  original_filename: string;
  content_type: string;
  file_size: number;
  created_at: string;
}
