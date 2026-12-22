import { UserRole } from './auth.model';
import { AuditLogItem } from './audit.model';
import { NotificationItem } from './notification.model';
import { Organization } from './organization.model';
import { Project } from './project.model';
import { TaskItem } from './task.model';

export interface ProjectProgressItem {
  id: string;
  name: string;
  status: string;
  priority: string;
  total_tasks: number;
  completed_tasks: number;
  progress_percent: number;
}

export interface MonthlyCountItem {
  month: string;
  count: number;
}

export interface SuperAdminDashboard {
  total_organizations: number;
  active_organizations: number;
  inactive_organizations: number;
  registration_trend: MonthlyCountItem[];
  recent_organizations: Organization[];
  recent_platform_activity: AuditLogItem[];
}

export interface OrgAdminDashboard {
  total_employees: number;
  active_employees: number;
  inactive_employees: number;
  total_projects: number;
  active_projects: number;
  project_status_summary: Record<string, number>;
  total_tasks: number;
  completed_tasks: number;
  pending_tasks: number;
  overdue_tasks: number;
  task_status_summary: Record<string, number>;
  project_progress: ProjectProgressItem[];
  recent_activity: AuditLogItem[];
}

export interface ProjectManagerDashboard {
  managed_projects_count: number;
  active_projects_count: number;
  managed_projects: ProjectProgressItem[];
  total_tasks: number;
  assigned_tasks: number;
  completed_tasks: number;
  pending_tasks: number;
  overdue_tasks: number;
  task_status_summary: Record<string, number>;
  task_priority_summary: Record<string, number>;
  upcoming_tasks: TaskItem[];
  recent_activity: AuditLogItem[];
}

export interface TeamMemberDashboard {
  my_tasks_total: number;
  in_progress_tasks: number;
  completed_tasks: number;
  pending_tasks: number;
  overdue_tasks: number;
  due_soon_tasks: number;
  completion_percent: number;
  task_status_summary: Record<string, number>;
  task_priority_summary: Record<string, number>;
  upcoming_tasks: TaskItem[];
  my_tasks: TaskItem[];
  my_projects: Project[];
  recent_notifications: NotificationItem[];
}

export interface DashboardResponse {
  role: UserRole;
  super_admin?: SuperAdminDashboard;
  org_admin?: OrgAdminDashboard;
  project_manager?: ProjectManagerDashboard;
  team_member?: TeamMemberDashboard;
}
