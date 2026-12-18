export interface AuditLogItem {
  id: string;
  organization_id?: string | null;
  actor_id: string;
  actor_name?: string;
  actor_email?: string;
  action: string;
  entity_type: string;
  entity_id?: string | null;
  details?: string;
  created_at: string;
}
