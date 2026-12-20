import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiResponse } from '../models/api-response.model';
import { AccountStatus } from '../models/auth.model';
import {
  CreateOrganizationRequest,
  Organization,
  OrganizationRegistrationResponse,
  UpdateOrganizationRequest,
} from '../models/organization.model';

@Injectable({ providedIn: 'root' })
export class OrganizationService {
  private readonly http = inject(HttpClient);
  private readonly apiUrl = `${environment.apiUrl}/organizations`;

  listOrganizations(search?: string, status?: string): Observable<ApiResponse<Organization[]>> {
    let params = new HttpParams();
    if (search?.trim()) {
      params = params.set('search', search.trim());
    }
    if (status?.trim()) {
      params = params.set('status', status.trim());
    }
    return this.http.get<ApiResponse<Organization[]>>(this.apiUrl, { params });
  }

  getOrganization(id: string): Observable<ApiResponse<Organization>> {
    return this.http.get<ApiResponse<Organization>>(`${this.apiUrl}/${id}`);
  }

  createOrganization(
    payload: CreateOrganizationRequest,
  ): Observable<ApiResponse<OrganizationRegistrationResponse>> {
    return this.http.post<ApiResponse<OrganizationRegistrationResponse>>(this.apiUrl, payload);
  }

  updateOrganization(
    id: string,
    payload: UpdateOrganizationRequest,
  ): Observable<ApiResponse<Organization>> {
    return this.http.put<ApiResponse<Organization>>(`${this.apiUrl}/${id}`, payload);
  }

  updateOrganizationStatus(id: string, status: AccountStatus): Observable<ApiResponse<Organization>> {
    return this.http.patch<ApiResponse<Organization>>(`${this.apiUrl}/${id}/status`, { status });
  }

  getMyOrganization(): Observable<ApiResponse<Organization>> {
    return this.http.get<ApiResponse<Organization>>(`${this.apiUrl}/me`);
  }

  updateMyOrganization(payload: UpdateOrganizationRequest): Observable<ApiResponse<Organization>> {
    return this.http.put<ApiResponse<Organization>>(`${this.apiUrl}/me`, payload);
  }
}
