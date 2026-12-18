export type ProjectPriority = 'LOW' | 'MEDIUM' | 'HIGH' | 'CRITICAL';
export type ProjectStatus = 'PLANNING' | 'ACTIVE' | 'ON_HOLD' | 'COMPLETED' | 'ARCHIVED';

export interface Project {
  id: string;
  organization_id: string;
  name: string;
  description?: string;
  start_date?: string | null;
  end_date?: string | null;
  priority: ProjectPriority;
  status: ProjectStatus;
  manager_id?: string | null;
  manager_name?: string;
  member_count: number;
  task_count: number;
  created_at: string;
  updated_at: string;
}

export interface CreateProjectRequest {
  name: string;
  description?: string;
  start_date?: string | null;
  end_date?: string | null;
  priority: ProjectPriority;
  status: ProjectStatus;
  manager_id?: string | null;
}

export interface ProjectMember {
  id: string;
  project_id: string;
  user_id: string;
  full_name: string;
  email: string;
  user_role: string;
  project_role: 'MANAGER' | 'MEMBER';
  created_at: string;
}

export interface AddProjectMemberRequest {
  user_id: string;
  project_role: 'MANAGER' | 'MEMBER';
}
