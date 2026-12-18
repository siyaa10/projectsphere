import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiResponse } from '../models/api-response.model';
import { PaginatedResponse } from '../models/pagination.model';
import {
  CreateTaskRequest,
  TaskAttachment,
  TaskComment,
  TaskItem,
  TaskStatus,
  UpdateTaskRequest,
} from '../models/task.model';

export interface TaskListQuery {
  search?: string;
  status?: string;
  priority?: string;
  project_id?: string;
  assignee_id?: string;
  overdue?: boolean;
  page?: number;
  page_size?: number;
  sort_by?: string;
  sort_dir?: 'asc' | 'desc';
}

@Injectable({ providedIn: 'root' })
export class TaskService {
  private readonly http = inject(HttpClient);
  private readonly apiUrl = `${environment.apiUrl}/tasks`;
  private readonly attachmentsUrl = `${environment.apiUrl}/attachments`;

  listTasks(
    query: TaskListQuery = {},
    mineOnly = false,
  ): Observable<ApiResponse<PaginatedResponse<TaskItem>>> {
    let params = new HttpParams();
    if (query.search?.trim()) params = params.set('search', query.search.trim());
    if (query.status) params = params.set('status', query.status);
    if (query.priority) params = params.set('priority', query.priority);
    if (query.project_id) params = params.set('project_id', query.project_id);
    if (query.assignee_id) params = params.set('assignee_id', query.assignee_id);
    if (query.overdue) params = params.set('overdue', 'true');
    if (query.page) params = params.set('page', String(query.page));
    if (query.page_size) params = params.set('page_size', String(query.page_size));
    if (query.sort_by) params = params.set('sort_by', query.sort_by);
    if (query.sort_dir) params = params.set('sort_dir', query.sort_dir);

    const url = mineOnly ? `${this.apiUrl}/my` : this.apiUrl;
    return this.http.get<ApiResponse<PaginatedResponse<TaskItem>>>(url, { params });
  }

  getTask(id: string): Observable<ApiResponse<TaskItem>> {
    return this.http.get<ApiResponse<TaskItem>>(`${this.apiUrl}/${id}`);
  }

  createTask(payload: CreateTaskRequest): Observable<ApiResponse<TaskItem>> {
    return this.http.post<ApiResponse<TaskItem>>(this.apiUrl, payload);
  }

  updateTask(id: string, payload: UpdateTaskRequest): Observable<ApiResponse<TaskItem>> {
    return this.http.put<ApiResponse<TaskItem>>(`${this.apiUrl}/${id}`, payload);
  }

  updateTaskStatus(id: string, status: TaskStatus): Observable<ApiResponse<TaskItem>> {
    return this.http.patch<ApiResponse<TaskItem>>(`${this.apiUrl}/${id}/status`, { status });
  }

  deleteTask(id: string): Observable<ApiResponse<null>> {
    return this.http.delete<ApiResponse<null>>(`${this.apiUrl}/${id}`);
  }

  listComments(taskId: string): Observable<ApiResponse<TaskComment[]>> {
    return this.http.get<ApiResponse<TaskComment[]>>(`${this.apiUrl}/${taskId}/comments`);
  }

  addComment(taskId: string, content: string): Observable<ApiResponse<TaskComment>> {
    return this.http.post<ApiResponse<TaskComment>>(`${this.apiUrl}/${taskId}/comments`, {
      content,
    });
  }

  deleteComment(taskId: string, commentId: string): Observable<ApiResponse<null>> {
    return this.http.delete<ApiResponse<null>>(
      `${this.apiUrl}/${taskId}/comments/${commentId}`,
    );
  }

  listAttachments(taskId: string): Observable<ApiResponse<TaskAttachment[]>> {
    return this.http.get<ApiResponse<TaskAttachment[]>>(`${this.apiUrl}/${taskId}/attachments`);
  }

  uploadAttachment(taskId: string, file: File): Observable<ApiResponse<TaskAttachment>> {
    const formData = new FormData();
    formData.append('file', file);
    return this.http.post<ApiResponse<TaskAttachment>>(
      `${this.apiUrl}/${taskId}/attachments`,
      formData,
    );
  }

  downloadAttachment(attachmentId: string): Observable<Blob> {
    return this.http.get(`${this.attachmentsUrl}/${attachmentId}/download`, {
      responseType: 'blob',
    });
  }
}
