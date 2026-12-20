import { AccountStatus } from './auth.model';

export interface Organization {
  id: string;
  name: string;
  code: string;
  contact_email: string;
  contact_phone?: string;
  address?: string;
  status: AccountStatus;
  created_at: string;
  updated_at: string;
}

export interface CreateOrganizationRequest {
  name: string;
  contact_email: string;
  contact_phone?: string;
  address?: string;
  admin_full_name: string;
  admin_email: string;
}

export interface OnboardingInfo {
  admin_user_id: string;
  admin_full_name: string;
  admin_email: string;
  admin_status: AccountStatus;
  expires_at: string;
  email_configured: boolean;
  email_sent: boolean;
  message: string;
  dev_invitation_token?: string;
  dev_invitation_path?: string;
}

export interface OrganizationRegistrationResponse extends Organization {
  onboarding: OnboardingInfo;
}

export interface UpdateOrganizationRequest {
  name: string;
  contact_email: string;
  contact_phone?: string;
  address?: string;
}

export interface UpdateStatusRequest {
  status: AccountStatus;
}
