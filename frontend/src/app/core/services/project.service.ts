import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiResponse } from '../models/api-response.model';
import { PaginatedResponse } from '../models/pagination.model';
import { Employee } from '../models/user.model';
import {
  AddProjectMemberRequest,
  CreateProjectRequest,
  Project,
  ProjectMember,
} from '../models/project.model';

export interface ProjectListQuery {
  search?: string;
  status?: string;
  priority?: string;
  manager_id?: string;
  page?: number;
  page_size?: number;
  sort_by?: string;
  sort_dir?: 'asc' | 'desc';
}

@Injectable({ providedIn: 'root' })
export class ProjectService {
  private readonly http = inject(HttpClient);
  private readonly apiUrl = `${environment.apiUrl}/projects`;

  listProjects(query: ProjectListQuery = {}): Observable<ApiResponse<PaginatedResponse<Project>>> {
    let params = new HttpParams();
    if (query.search?.trim()) params = params.set('search', query.search.trim());
    if (query.status) params = params.set('status', query.status);
    if (query.priority) params = params.set('priority', query.priority);
    if (query.manager_id) params = params.set('manager_id', query.manager_id);
    if (query.page) params = params.set('page', String(query.page));
    if (query.page_size) params = params.set('page_size', String(query.page_size));
    if (query.sort_by) params = params.set('sort_by', query.sort_by);
    if (query.sort_dir) params = params.set('sort_dir', query.sort_dir);

    return this.http.get<ApiResponse<PaginatedResponse<Project>>>(this.apiUrl, { params });
  }

  getProject(id: string): Observable<ApiResponse<Project>> {
    return this.http.get<ApiResponse<Project>>(`${this.apiUrl}/${id}`);
  }

  createProject(payload: CreateProjectRequest): Observable<ApiResponse<Project>> {
    return this.http.post<ApiResponse<Project>>(this.apiUrl, payload);
  }

  updateProject(id: string, payload: CreateProjectRequest): Observable<ApiResponse<Project>> {
    return this.http.put<ApiResponse<Project>>(`${this.apiUrl}/${id}`, payload);
  }

  deleteProject(id: string): Observable<ApiResponse<null>> {
    return this.http.delete<ApiResponse<null>>(`${this.apiUrl}/${id}`);
  }

  listMembers(projectId: string): Observable<ApiResponse<ProjectMember[]>> {
    return this.http.get<ApiResponse<ProjectMember[]>>(`${this.apiUrl}/${projectId}/members`);
  }

  addMember(
    projectId: string,
    payload: AddProjectMemberRequest,
  ): Observable<ApiResponse<ProjectMember>> {
    return this.http.post<ApiResponse<ProjectMember>>(
      `${this.apiUrl}/${projectId}/members`,
      payload,
    );
  }

  removeMember(projectId: string, userId: string): Observable<ApiResponse<null>> {
    return this.http.delete<ApiResponse<null>>(
      `${this.apiUrl}/${projectId}/members/${userId}`,
    );
  }

  getCandidateEmployees(): Observable<ApiResponse<Employee[]>> {
    return this.http.get<ApiResponse<Employee[]>>(`${this.apiUrl}/candidates`, {
      params: new HttpParams().set('status', 'ACTIVE'),
    });
  }
}
