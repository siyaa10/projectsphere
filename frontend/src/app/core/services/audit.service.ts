import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiResponse } from '../models/api-response.model';
import { PaginatedResponse } from '../models/pagination.model';
import { AuditLogItem } from '../models/audit.model';

@Injectable({ providedIn: 'root' })
export class AuditService {
  private readonly http = inject(HttpClient);
  private readonly apiUrl = `${environment.apiUrl}/audit-logs`;

  listLogs(
    search?: string,
    entityType?: string,
    page = 1,
    pageSize = 20,
  ): Observable<ApiResponse<PaginatedResponse<AuditLogItem>>> {
    let params = new HttpParams()
      .set('page', String(page))
      .set('page_size', String(pageSize));
    if (search?.trim()) params = params.set('search', search.trim());
    if (entityType) params = params.set('entity_type', entityType);

    return this.http.get<ApiResponse<PaginatedResponse<AuditLogItem>>>(this.apiUrl, { params });
  }
}
