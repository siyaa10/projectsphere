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
