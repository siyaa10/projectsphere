export interface ValidateInvitationResponse {
  organization_name: string;
  organization_code: string;
  admin_full_name: string;
  admin_email: string;
  expires_at: string;
}

export interface AcceptInvitationRequest {
  token: string;
  password: string;
}

export interface AcceptInvitationResponse {
  user_id: string;
  organization_id: string;
  email: string;
  status: string;
}
