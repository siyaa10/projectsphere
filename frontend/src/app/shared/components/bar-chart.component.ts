import { Component, computed, input } from '@angular/core';
import { CommonModule } from '@angular/common';
import { ChartSegment } from './donut-chart.component';

@Component({
  selector: 'app-bar-chart',
  standalone: true,
  imports: [CommonModule],
  template: `
    @if (total() === 0) {
      <div class="chart-empty">
        <p>{{ emptyMessage() }}</p>
      </div>
    } @else {
      <div class="bar-list" role="img" [attr.aria-label]="ariaLabel()">
        @for (row of rows(); track row.label) {
          <div class="bar-row">
            <div class="bar-header">
              <span class="bar-label">{{ row.label }}</span>
              <span class="bar-val">{{ row.value }} ({{ row.sharePercent }}%)</span>
            </div>
            <div class="bar-track" [title]="row.label + ': ' + row.value">
              <div
                class="bar-fill"
                [style.width.%]="row.widthPercent"
                [style.background-color]="row.color"
              ></div>
            </div>
          </div>
        }
      </div>
    }
  `,
  styles: [
    `
      .chart-empty {
        padding: 2rem 1rem;
        text-align: center;
        color: var(--text-muted);
        font-size: 0.86rem;
      }

      .bar-list {
        display: flex;
        flex-direction: column;
        gap: 0.85rem;
      }

      .bar-header {
        display: flex;
        justify-content: space-between;
        align-items: baseline;
        font-size: 0.82rem;
        margin-bottom: 0.3rem;
      }

      .bar-label {
        font-weight: 500;
        color: var(--text-secondary);
      }

      .bar-val {
        font-weight: 600;
        color: var(--text-primary);
        font-variant-numeric: tabular-nums;
      }

      .bar-track {
        height: 9px;
        background: var(--bg-subtle);
        border-radius: 9999px;
        overflow: hidden;
      }

      .bar-fill {
        height: 100%;
        border-radius: 9999px;
        transition: width 0.25s ease;
      }
    `,
  ],
})
export class BarChartComponent {
  readonly items = input.required<ChartSegment[]>();
  readonly emptyMessage = input<string>('No records available yet.');
  readonly ariaLabel = input<string>('Comparison bar chart');

  readonly total = computed(() =>
    this.items().reduce((acc, i) => acc + Math.max(0, i.value), 0),
  );

  readonly rows = computed(() => {
    const sum = this.total();
    const maxVal = Math.max(...this.items().map((i) => Math.max(0, i.value)), 1);
    return this.items().map((i) => {
      const val = Math.max(0, i.value);
      return {
        ...i,
        value: val,
        widthPercent: val === 0 ? 0 : Math.max(4, Math.round((val / maxVal) * 100)),
        sharePercent: sum > 0 ? Math.round((val / sum) * 100) : 0,
      };
    });
  });
}
