import { Component, OnInit, inject, signal } from '@angular/core';
import { CommonModule, DatePipe } from '@angular/common';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { FormBuilder, FormsModule, ReactiveFormsModule, Validators } from '@angular/forms';
import { HttpErrorResponse } from '@angular/common/http';
import { TaskService } from '../../core/services/task.service';
import { ToastService } from '../../core/services/toast.service';
import { TaskAttachment, TaskComment, TaskItem, TaskStatus } from '../../core/models/task.model';
import { ApiErrorResponse } from '../../core/models/api-response.model';
import { StatusBadgeComponent } from '../../shared/components/status-badge.component';

@Component({
  selector: 'app-task-detail',
  standalone: true,
  imports: [CommonModule, RouterLink, FormsModule, ReactiveFormsModule, DatePipe, StatusBadgeComponent],
  template: `
    <div class="page-header">
      <div>
        <a routerLink="/tasks" class="back-link">&larr; Back to Tasks</a>
        <h1>{{ task()?.title || 'Task Details' }}</h1>
      </div>
    </div>

    @if (loading()) {
      <div class="card card-body loading-state">
        <span class="spinner"></span>
        <p>Loading task...</p>
      </div>
    } @else if (errorMessage()) {
      <div class="alert alert-error">{{ errorMessage() }}</div>
    } @else if (task(); as t) {
      <div class="task-layout">
        <!-- Left: Details & Comments -->
        <div class="left-col">
          <div class="card">
            <div class="card-header">
              <h3>Task Details</h3>
              <div class="badges">
                <app-status-badge [status]="t.priority" variant="role" />
                <select class="form-control status-inline" [ngModel]="t.status" (ngModelChange)="updateStatus($event)">
                  <option value="TODO">TODO</option>
                  <option value="IN_PROGRESS">IN PROGRESS</option>
                  <option value="IN_REVIEW">IN REVIEW</option>
                  <option value="COMPLETED">COMPLETED</option>
                </select>
              </div>
            </div>
            <div class="card-body">
              <p class="desc">{{ t.description || 'No description provided.' }}</p>
              <div class="meta-grid">
                <div><span class="label">Project</span><strong>{{ t.project_name }}</strong></div>
                <div><span class="label">Assignee</span><strong>{{ t.assignee_name || 'Unassigned' }}</strong></div>
                <div><span class="label">Created By</span><span>{{ t.created_by_name || '—' }}</span></div>
                <div><span class="label">Due Date</span><span>{{ t.due_date ? (t.due_date | date: 'mediumDate') : '—' }}</span></div>
              </div>
            </div>
          </div>

          <div class="card">
            <div class="card-header">
              <h3>Comments ({{ comments().length }})</h3>
            </div>
            <div class="card-body">
              <form class="comment-form" [formGroup]="commentForm" (ngSubmit)="postComment()">
                <textarea
                  rows="2"
                  class="form-control"
                  formControlName="content"
                  placeholder="Write a comment..."
                ></textarea>
                <button type="submit" class="btn btn-primary" [disabled]="postingComment()">
                  {{ postingComment() ? 'Posting...' : 'Post Comment' }}
                </button>
              </form>

              @if (comments().length === 0) {
                <p class="muted">No comments yet.</p>
              } @else {
                <div class="comment-list">
                  @for (c of comments(); track c.id) {
                    <div class="comment-item">
                      <div class="comment-head">
                        <strong>{{ c.author_name || c.author_email }}</strong>
                        <span class="muted">{{ c.created_at | date: 'short' }}</span>
                      </div>
                      <p>{{ c.content }}</p>
                    </div>
                  }
                </div>
              }
            </div>
          </div>
        </div>

        <!-- Right: Attachments -->
        <div class="card">
          <div class="card-header">
            <h3>Attachments ({{ attachments().length }})</h3>
          </div>
          <div class="card-body">
            <div class="upload-box">
              <input type="file" (change)="onFileSelected($event)" />
              @if (uploading()) {
                <span class="muted">Uploading...</span>
              }
            </div>

            @if (attachments().length === 0) {
              <p class="muted">No deliverables uploaded yet.</p>
            } @else {
              <div class="att-list">
                @for (a of attachments(); track a.id) {
                  <div class="att-row">
                    <div>
                      <strong>{{ a.original_filename }}</strong>
                      <div class="muted">{{ (a.file_size / 1024) | number: '1.0-1' }} KB &middot; {{ a.uploader_name }}</div>
                    </div>
                    <button type="button" class="btn btn-secondary btn-sm" (click)="download(a)">
                      Download
                    </button>
                  </div>
                }
              </div>
            }
          </div>
        </div>
      </div>
    }
  `,
  styles: [
    `
      .back-link { font-size: 0.85rem; color: var(--brand-primary); text-decoration: none; display: inline-block; margin-bottom: 0.35rem; }
      .task-layout { display: grid; grid-template-columns: 1.4fr 1fr; gap: 1.5rem; align-items: start; }
      .left-col { display: flex; flex-direction: column; gap: 1.5rem; }
      .badges { display: flex; gap: 0.5rem; align-items: center; }
      .status-inline { width: auto; padding: 0.3rem 0.5rem; font-size: 0.8rem; }
      .desc { color: var(--text-secondary); margin-bottom: 1.25rem; }
      .meta-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 1rem; > div { display: flex; flex-direction: column; gap: 0.2rem; } }
      .label { font-size: 0.76rem; color: var(--text-muted); text-transform: uppercase; }
      .comment-form { display: flex; flex-direction: column; gap: 0.6rem; margin-bottom: 1.25rem; align-items: flex-start; }
      .comment-list { display: flex; flex-direction: column; gap: 0.85rem; }
      .comment-item { padding: 0.75rem; background: var(--bg-subtle); border-radius: var(--radius-sm); }
      .comment-head { display: flex; justify-content: space-between; margin-bottom: 0.3rem; font-size: 0.82rem; }
      .upload-box { margin-bottom: 1.25rem; padding: 0.85rem; border: 1px dashed var(--border-color); border-radius: var(--radius-sm); }
      .att-list { display: flex; flex-direction: column; gap: 0.75rem; }
      .att-row { display: flex; justify-content: space-between; align-items: center; gap: 0.75rem; padding-bottom: 0.6rem; border-bottom: 1px solid var(--border-color); }
      .muted { font-size: 0.8rem; color: var(--text-muted); }
      @media (max-width: 960px) { .task-layout { grid-template-columns: 1fr; } }
    `,
  ],
})
export class TaskDetailComponent implements OnInit {
  private readonly route = inject(ActivatedRoute);
  private readonly taskService = inject(TaskService);
  private readonly toastService = inject(ToastService);
  private readonly fb = inject(FormBuilder);

  readonly task = signal<TaskItem | null>(null);
  readonly comments = signal<TaskComment[]>([]);
  readonly attachments = signal<TaskAttachment[]>([]);
  readonly loading = signal(false);
  readonly postingComment = signal(false);
  readonly uploading = signal(false);
  readonly errorMessage = signal<string | null>(null);

  private taskId = '';

  readonly commentForm = this.fb.nonNullable.group({
    content: ['', [Validators.required, Validators.maxLength(2000)]],
  });

  ngOnInit(): void {
    this.taskId = this.route.snapshot.paramMap.get('id') ?? '';
    this.loadTask();
  }

  loadTask(): void {
    this.loading.set(true);
    this.taskService.getTask(this.taskId).subscribe({
      next: (res) => {
        this.task.set(res.data);
        this.loading.set(false);
        this.loadComments();
        this.loadAttachments();
      },
      error: (err: HttpErrorResponse) => {
        this.loading.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.errorMessage.set(body?.error?.message ?? 'Failed to load task.');
      },
    });
  }

  loadComments(): void {
    this.taskService.listComments(this.taskId).subscribe({
      next: (res) => this.comments.set(res.data ?? []),
      error: () => {},
    });
  }

  loadAttachments(): void {
    this.taskService.listAttachments(this.taskId).subscribe({
      next: (res) => this.attachments.set(res.data ?? []),
      error: () => {},
    });
  }

  updateStatus(status: TaskStatus): void {
    this.taskService.updateTaskStatus(this.taskId, status).subscribe({
      next: (res) => {
        this.task.set(res.data);
        this.toastService.success('Status updated.');
      },
      error: (err: HttpErrorResponse) => {
        const body = err.error as ApiErrorResponse | undefined;
        this.toastService.error(body?.error?.message ?? 'Failed to update status.');
      },
    });
  }

  postComment(): void {
    if (this.commentForm.invalid) return;
    this.postingComment.set(true);
    this.taskService.addComment(this.taskId, this.commentForm.controls.content.value).subscribe({
      next: () => {
        this.postingComment.set(false);
        this.commentForm.reset({ content: '' });
        this.toastService.success('Comment posted.');
        this.loadComments();
      },
      error: (err: HttpErrorResponse) => {
        this.postingComment.set(false);
        const body = err.error as ApiErrorResponse | undefined;
        this.toastService.error(body?.error?.message ?? 'Failed to post comment.');
      },
    });
  }

  onFileSelected(event: Event): void {
    const input = event.target as HTMLInputElement;
    const file = input.files?.[0];
    if (!file) return;

    this.uploading.set(true);
    this.taskService.uploadAttachment(this.taskId, file).subscribe({
      next: () => {
        this.uploading.set(false);
        input.value = '';
        this.toastService.success('File uploaded.');
        this.loadAttachments();
      },
      error: (err: HttpErrorResponse) => {
        this.uploading.set(false);
        input.value = '';
        const body = err.error as ApiErrorResponse | undefined;
        this.toastService.error(body?.error?.message ?? 'Failed to upload file.');
      },
    });
  }

  download(att: TaskAttachment): void {
    this.taskService.downloadAttachment(att.id).subscribe({
      next: (blob) => {
        const url = URL.createObjectURL(blob);
        const a = document.createElement('a');
        a.href = url;
        a.download = att.original_filename;
        a.click();
        URL.revokeObjectURL(url);
      },
      error: () => {
        this.toastService.error('Failed to download file.');
      },
    });
  }
}
