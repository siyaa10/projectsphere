export interface ApiResponse<T> {
  success: boolean;
  message?: string;
  data: T;
}

export interface ApiErrorDetail {
  code: string;
  message: string;
  details?: Record<string, string>;
}

export interface ApiErrorResponse {
  success: boolean;
  error: ApiErrorDetail;
}
