import { Injectable, computed, inject, signal } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Router } from '@angular/router';
import { Observable, tap } from 'rxjs';
import { environment } from '../../../environments/environment';
import { ApiResponse } from '../models/api-response.model';
import { LoginRequest, LoginResponse, UserRole, UserSummary } from '../models/auth.model';

const TOKEN_STORAGE_KEY = 'projectsphere_access_token';
const USER_STORAGE_KEY = 'projectsphere_user';

@Injectable({ providedIn: 'root' })
export class AuthService {
  private readonly http = inject(HttpClient);
  private readonly router = inject(Router);
  private readonly apiUrl = `${environment.apiUrl}/auth`;

  private readonly _user = signal<UserSummary | null>(this.loadStoredUser());
  private readonly _token = signal<string | null>(this.loadStoredToken());

  readonly currentUser = this._user.asReadonly();
  readonly token = this._token.asReadonly();
  readonly isAuthenticated = computed(() => !!this._token() && !!this._user());
  readonly userRole = computed<UserRole | null>(() => this._user()?.role ?? null);

  login(payload: LoginRequest): Observable<ApiResponse<LoginResponse>> {
    return this.http.post<ApiResponse<LoginResponse>>(`${this.apiUrl}/login`, payload).pipe(
      tap((res) => {
        if (res.success && res.data) {
          this.persistSession(res.data.access_token, res.data.user);
        }
      }),
    );
  }

  fetchMe(): Observable<ApiResponse<UserSummary>> {
    return this.http.get<ApiResponse<UserSummary>>(`${this.apiUrl}/me`).pipe(
      tap((res) => {
        if (res.success && res.data) {
          this._user.set(res.data);
          this.getStorage()?.setItem(USER_STORAGE_KEY, JSON.stringify(res.data));
        }
      }),
    );
  }

  logout(): void {
    const hasToken = !!this._token();
    if (hasToken) {
      this.http.post(`${this.apiUrl}/logout`, {}).subscribe({ error: () => {} });
    }
    this.clearSession();
    void this.router.navigate(['/login']);
  }

  clearSession(): void {
    this._token.set(null);
    this._user.set(null);
    const storage = this.getStorage();
    storage?.removeItem(TOKEN_STORAGE_KEY);
    storage?.removeItem(USER_STORAGE_KEY);
  }

  getDefaultRouteForRole(role: UserRole | null): string {
    if (!role) return '/login';
    return '/dashboard';
  }

  private persistSession(token: string, user: UserSummary): void {
    this._token.set(token);
    this._user.set(user);
    const storage = this.getStorage();
    storage?.setItem(TOKEN_STORAGE_KEY, token);
    storage?.setItem(USER_STORAGE_KEY, JSON.stringify(user));
  }

  private loadStoredToken(): string | null {
    return this.getStorage()?.getItem(TOKEN_STORAGE_KEY) ?? null;
  }

  private loadStoredUser(): UserSummary | null {
    const raw = this.getStorage()?.getItem(USER_STORAGE_KEY);
    if (!raw) return null;
    try {
      return JSON.parse(raw) as UserSummary;
    } catch {
      return null;
    }
  }

  private getStorage(): Storage | null {
    if (typeof localStorage !== 'undefined' && typeof localStorage.getItem === 'function') {
      return localStorage;
    }
    return null;
  }
}
