import { Injectable, inject, signal } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiResponse } from '../models/api-response.model';
import { PaginatedResponse } from '../models/pagination.model';
import { NotificationItem, UnreadCountResponse } from '../models/notification.model';

@Injectable({ providedIn: 'root' })
export class NotificationService {
  private readonly http = inject(HttpClient);
  private readonly apiUrl = `${environment.apiUrl}/notifications`;

  readonly unreadCount = signal(0);

  listNotifications(
    unreadOnly?: boolean,
    page = 1,
    pageSize = 15,
  ): Observable<ApiResponse<PaginatedResponse<NotificationItem>>> {
    let params = new HttpParams()
      .set('page', String(page))
      .set('page_size', String(pageSize));
    if (unreadOnly !== undefined) {
      params = params.set('unread_only', String(unreadOnly));
    }
    return this.http.get<ApiResponse<PaginatedResponse<NotificationItem>>>(this.apiUrl, {
      params,
    });
  }

  refreshUnreadCount(): void {
    this.http
      .get<ApiResponse<UnreadCountResponse>>(`${this.apiUrl}/unread-count`)
      .subscribe({
        next: (res) => {
          if (res.success && res.data) {
            this.unreadCount.set(res.data.unread_count);
          }
        },
        error: () => {},
      });
  }

  markAsRead(id: string): Observable<ApiResponse<NotificationItem>> {
    return this.http
      .patch<ApiResponse<NotificationItem>>(`${this.apiUrl}/${id}/read`, {})
      .pipe(tap(() => this.refreshUnreadCount()));
  }

  markAllAsRead(): Observable<ApiResponse<null>> {
    return this.http
      .patch<ApiResponse<null>>(`${this.apiUrl}/read-all`, {})
      .pipe(tap(() => this.unreadCount.set(0)));
  }
}
