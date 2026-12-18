import { AccountStatus, UserRole } from './auth.model';

export interface Employee {
  id: string;
  organization_id?: string;
  full_name: string;
  email: string;
  role: UserRole;
  status: AccountStatus;
  created_at: string;
  updated_at: string;
}

export interface CreateUserRequest {
  full_name: string;
  email: string;
  password: string;
  role: 'PROJECT_MANAGER' | 'TEAM_MEMBER';
}

export interface UpdateUserRequest {
  full_name: string;
  email: string;
  role: 'PROJECT_MANAGER' | 'TEAM_MEMBER';
}
