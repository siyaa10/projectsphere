export type UserRole =
  | 'SUPER_ADMIN'
  | 'ORGANIZATION_ADMIN'
  | 'PROJECT_MANAGER'
  | 'TEAM_MEMBER';

export type AccountStatus = 'ACTIVE' | 'INACTIVE';

export interface LoginRequest {
  email: string;
  password: string;
}

export interface UserSummary {
  id: string;
  organization_id?: string | null;
  organization_name?: string | null;
  organization_code?: string | null;
  full_name: string;
  email: string;
  role: UserRole;
  status: AccountStatus;
  created_at: string;
  updated_at: string;
}

export interface LoginResponse {
  access_token: string;
  token_type: string;
  expires_at: string;
  user: UserSummary;
}
