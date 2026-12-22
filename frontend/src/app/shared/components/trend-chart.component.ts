import { Component, computed, input } from '@angular/core';
import { CommonModule } from '@angular/common';
import { MonthlyCountItem } from '../../core/models/dashboard.model';

@Component({
  selector: 'app-trend-chart',
  standalone: true,
  imports: [CommonModule],
  template: `
    @if (points().length < 2) {
      <div class="chart-empty">
        @if (points().length === 1) {
          <p>
            {{ points()[0].count }} organization(s) registered in {{ points()[0].month }}. A
            multi-month trend line will appear once registrations span 2+ months.
          </p>
        } @else {
          <p>{{ emptyMessage() }}</p>
        }
      </div>
    } @else {
      <div class="trend-wrap">
        <svg viewBox="0 0 360 130" class="trend-svg" role="img" [attr.aria-label]="ariaLabel()">
          <defs>
            <linearGradient id="trendGrad" x1="0" y1="0" x2="0" y2="1">
              <stop offset="0%" stop-color="#4f46e5" stop-opacity="0.22" />
              <stop offset="100%" stop-color="#4f46e5" stop-opacity="0.01" />
            </linearGradient>
          </defs>

          <line x1="28" y1="18" x2="342" y2="18" stroke="#e2e8f0" stroke-dasharray="3 3" />
          <line x1="28" y1="56" x2="342" y2="56" stroke="#e2e8f0" stroke-dasharray="3 3" />
          <line x1="28" y1="95" x2="342" y2="95" stroke="#cbd5e1" />

          <path [attr.d]="areaPath()" fill="url(#trendGrad)" />
          <path [attr.d]="linePath()" fill="none" stroke="#4f46e5" stroke-width="2.5" stroke-linecap="round" />

          @for (pt of plotted(); track pt.month) {
            <circle [attr.cx]="pt.x" [attr.cy]="pt.y" r="4" fill="#4f46e5" stroke="#ffffff" stroke-width="1.5">
              <title>{{ pt.month }}: {{ pt.count }}</title>
            </circle>
            <text [attr.x]="pt.x" y="114" text-anchor="middle" class="axis-label">{{ pt.month }}</text>
            <text [attr.x]="pt.x" [attr.y]="pt.y - 8" text-anchor="middle" class="val-label">{{ pt.count }}</text>
          }
        </svg>
      </div>
    }
  `,
  styles: [
    `
      .chart-empty {
        padding: 1.75rem 1rem;
        text-align: center;
        color: var(--text-muted);
        font-size: 0.85rem;
      }

      .trend-wrap {
        width: 100%;
        overflow-x: auto;
      }

      .trend-svg {
        width: 100%;
        min-width: 280px;
        height: auto;
        display: block;
      }

      .axis-label {
        font-size: 9px;
        fill: #64748b;
      }

      .val-label {
        font-size: 9.5px;
        font-weight: 600;
        fill: #0f172a;
      }
    `,
  ],
})
export class TrendChartComponent {
  readonly points = input.required<MonthlyCountItem[]>();
  readonly emptyMessage = input<string>('No historical registration data available.');
  readonly ariaLabel = input<string>('Monthly registration trend');

  readonly plotted = computed(() => {
    const pts = this.points();
    if (pts.length < 2) return [];
    const maxCount = Math.max(...pts.map((p) => p.count), 1);
    const startX = 36;
    const endX = 334;
    const topY = 20;
    const baseY = 95;
    const spanX = endX - startX;

    return pts.map((p, idx) => {
      const x = startX + (idx / (pts.length - 1)) * spanX;
      const y = baseY - (p.count / maxCount) * (baseY - topY);
      return { ...p, x, y };
    });
  });

  readonly linePath = computed(() => {
    const pts = this.plotted();
    if (pts.length === 0) return '';
    return pts.map((p, i) => `${i === 0 ? 'M' : 'L'} ${p.x.toFixed(1)} ${p.y.toFixed(1)}`).join(' ');
  });

  readonly areaPath = computed(() => {
    const pts = this.plotted();
    if (pts.length === 0) return '';
    const line = this.linePath();
    const last = pts[pts.length - 1];
    const first = pts[0];
    return `${line} L ${last.x.toFixed(1)} 95 L ${first.x.toFixed(1)} 95 Z`;
  });
}
