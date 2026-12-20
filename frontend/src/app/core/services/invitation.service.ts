import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiResponse } from '../models/api-response.model';
import {
  AcceptInvitationRequest,
  AcceptInvitationResponse,
  ValidateInvitationResponse,
} from '../models/invitation.model';

@Injectable({ providedIn: 'root' })
export class InvitationService {
  private readonly http = inject(HttpClient);
  private readonly apiUrl = `${environment.apiUrl}/invitations`;

  validateInvitation(token: string): Observable<ApiResponse<ValidateInvitationResponse>> {
    const params = new HttpParams().set('token', token);
    return this.http.get<ApiResponse<ValidateInvitationResponse>>(`${this.apiUrl}/validate`, {
      params,
    });
  }

  acceptInvitation(
    payload: AcceptInvitationRequest,
  ): Observable<ApiResponse<AcceptInvitationResponse>> {
    return this.http.post<ApiResponse<AcceptInvitationResponse>>(`${this.apiUrl}/accept`, payload);
  }
}
