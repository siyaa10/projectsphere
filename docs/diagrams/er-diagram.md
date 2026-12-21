# ProjectSphere Entity Relationship Diagram (ERD)

Derived directly from `backend/ent/schema/` and `backend/migrations/001_initial_schema.sql`–`003_user_invitations.sql`.

```mermaid
erDiagram
    ORGANIZATIONS {
        uuid id PK
        string name UK "max 150"
        string code UK "max 64, backend slug"
        string contact_email UK "max 255"
        string contact_phone "nullable, max 32"
        string address "nullable, max 500"
        enum status "ACTIVE | INACTIVE"
        timestamp created_at
        timestamp updated_at
    }

    USERS {
        uuid id PK
        uuid organization_id FK "nullable (SUPER_ADMIN only)"
        string full_name "max 150"
        string email UK "max 255"
        string password_hash "bcrypt, sensitive"
        enum role "SUPER_ADMIN | ORGANIZATION_ADMIN | PROJECT_MANAGER | TEAM_MEMBER"
        enum status "ACTIVE | INACTIVE"
        timestamp created_at
        timestamp updated_at
    }

    USER_INVITATIONS {
        uuid id PK
        uuid organization_id FK
        uuid user_id FK
        string email "max 255"
        string token_hash UK "SHA-256 hex, sensitive"
        timestamp expires_at "24h TTL"
        timestamp consumed_at "nullable, one-time use"
        uuid created_by_id FK
        timestamp created_at
        timestamp updated_at
    }

    PROJECTS {
        uuid id PK
        uuid organization_id FK
        string name "max 150"
        string description "nullable, max 2000"
        timestamp start_date "nullable"
        timestamp end_date "nullable"
        enum priority "LOW | MEDIUM | HIGH | CRITICAL"
        enum status "PLANNING | ACTIVE | ON_HOLD | COMPLETED | ARCHIVED"
        uuid manager_id FK "nullable"
        timestamp created_at
        timestamp updated_at
    }

    PROJECT_MEMBERS {
        uuid id PK
        uuid organization_id FK
        uuid project_id FK
        uuid user_id FK "UK(project_id, user_id)"
        enum project_role "MANAGER | MEMBER"
        timestamp created_at
        timestamp updated_at
    }

    TASKS {
        uuid id PK
        uuid organization_id FK
        uuid project_id FK
        string title "max 200"
        string description "nullable, max 4000"
        uuid assignee_id FK "nullable"
        uuid created_by_id FK
        enum priority "LOW | MEDIUM | HIGH | CRITICAL"
        enum status "TODO | IN_PROGRESS | IN_REVIEW | COMPLETED"
        timestamp due_date "nullable"
        timestamp created_at
        timestamp updated_at
    }

    TASK_COMMENTS {
        uuid id PK
        uuid organization_id FK
        uuid task_id FK
        uuid author_id FK
        string content "max 2000"
        timestamp created_at
        timestamp updated_at
    }

    ATTACHMENTS {
        uuid id PK
        uuid organization_id FK
        uuid task_id FK
        uuid uploaded_by_id FK
        string original_filename "max 255"
        string stored_filename UK "UUID + ext, max 255"
        string content_type "max 128"
        int64 file_size "> 0"
        timestamp created_at
        timestamp updated_at
    }

    NOTIFICATIONS {
        uuid id PK
        uuid organization_id FK "nullable"
        uuid user_id FK
        string type "max 64"
        string title "max 200"
        string message "max 1000"
        string entity_type "nullable, max 64"
        uuid entity_id "nullable"
        bool is_read "default false"
        timestamp read_at "nullable"
        timestamp created_at
        timestamp updated_at
    }

    AUDIT_LOGS {
        uuid id PK
        uuid organization_id FK "nullable (platform logs)"
        uuid actor_id FK
        string action "max 64"
        string entity_type "max 64"
        uuid entity_id "nullable"
        string details "nullable, max 2000"
        timestamp created_at
        timestamp updated_at
    }

    ORGANIZATIONS o|--o{ USERS : "has (nullable for SUPER_ADMIN)"
    ORGANIZATIONS ||--o{ USER_INVITATIONS : "scopes"
    ORGANIZATIONS ||--o{ PROJECTS : "owns"
    ORGANIZATIONS ||--o{ PROJECT_MEMBERS : "scopes"
    ORGANIZATIONS ||--o{ TASKS : "scopes"
    ORGANIZATIONS ||--o{ TASK_COMMENTS : "scopes"
    ORGANIZATIONS ||--o{ ATTACHMENTS : "scopes"
    ORGANIZATIONS o|--o{ NOTIFICATIONS : "scopes (nullable)"
    ORGANIZATIONS o|--o{ AUDIT_LOGS : "scopes (nullable for platform)"

    USERS ||--o{ USER_INVITATIONS : "invited_user"
    USERS ||--o{ USER_INVITATIONS : "created_by"
    USERS o|--o{ PROJECTS : "manages (nullable)"
    USERS ||--o{ PROJECT_MEMBERS : "belongs_to"
    USERS o|--o{ TASKS : "assigned_to (nullable)"
    USERS ||--o{ TASKS : "created_by"
    USERS ||--o{ TASK_COMMENTS : "authors"
    USERS ||--o{ ATTACHMENTS : "uploads"
    USERS ||--o{ NOTIFICATIONS : "receives"
    USERS ||--o{ AUDIT_LOGS : "acts_in"

    PROJECTS ||--o{ PROJECT_MEMBERS : "has"
    PROJECTS ||--o{ TASKS : "contains"

    TASKS ||--o{ TASK_COMMENTS : "has"
    TASKS ||--o{ ATTACHMENTS : "has"
```
