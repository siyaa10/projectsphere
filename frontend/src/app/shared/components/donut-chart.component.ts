import { Component, computed, input, signal } from '@angular/core';
import { CommonModule } from '@angular/common';

export interface ChartSegment {
  label: string;
  value: number;
  color: string;
}

interface ComputedArc {
  label: string;
  value: number;
  color: string;
  percent: number;
  dashArray: string;
  dashOffset: number;
}

@Component({
  selector: 'app-donut-chart',
  standalone: true,
  imports: [CommonModule],
  template: `
    @if (total() === 0) {
      <div class="chart-empty">
        <p>{{ emptyMessage() }}</p>
      </div>
    } @else {
      <div class="donut-layout">
        <div class="svg-wrap">
          <svg viewBox="0 0 120 120" class="donut-svg" role="img" [attr.aria-label]="ariaLabel()">
            <circle cx="60" cy="60" r="44" fill="none" stroke="#e2e8f0" stroke-width="14" />
            @for (arc of arcs(); track arc.label) {
              <circle
                cx="60"
                cy="60"
                r="44"
                fill="none"
                [attr.stroke]="arc.color"
                [attr.stroke-width]="hovered() === arc.label ? 17 : 14"
                [attr.stroke-dasharray]="arc.dashArray"
                [attr.stroke-dashoffset]="arc.dashOffset"
                transform="rotate(-90 60 60)"
                class="arc-segment"
                (mouseenter)="hovered.set(arc.label)"
                (mouseleave)="hovered.set(null)"
              >
                <title>{{ arc.label }}: {{ arc.value }} ({{ arc.percent }}%)</title>
              </circle>
            }
          </svg>
          <div class="donut-center">
            <strong class="center-val">{{ total() }}</strong>
            <span class="center-lbl">{{ centerLabel() }}</span>
          </div>
        </div>

        <div class="legend-list">
          @for (arc of arcs(); track arc.label) {
            <div
              class="legend-item"
              [class.active]="hovered() === arc.label"
              (mouseenter)="hovered.set(arc.label)"
              (mouseleave)="hovered.set(null)"
            >
              <span class="legend-left">
                <span class="legend-dot" [style.background-color]="arc.color"></span>
                <span>{{ arc.label }}</span>
              </span>
              <span class="legend-right">
                <strong>{{ arc.value }}</strong>
                <span class="legend-pct">({{ arc.percent }}%)</span>
              </span>
            </div>
          }
        </div>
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

      .donut-layout {
        display: flex;
        align-items: center;
        gap: 1.5rem;
        flex-wrap: wrap;
      }

      .svg-wrap {
        position: relative;
        width: 148px;
        height: 148px;
        flex-shrink: 0;
        margin: 0 auto;
      }

      .donut-svg {
        width: 100%;
        height: 100%;
      }

      .arc-segment {
        transition: stroke-width 0.15s ease;
        cursor: pointer;
      }

      .donut-center {
        position: absolute;
        inset: 0;
        display: flex;
        flex-direction: column;
        align-items: center;
        justify-content: center;
        pointer-events: none;
      }

      .center-val {
        font-size: 1.35rem;
        font-weight: 700;
        line-height: 1.1;
        color: var(--text-primary);
        font-variant-numeric: tabular-nums;
      }

      .center-lbl {
        font-size: 0.7rem;
        text-transform: uppercase;
        letter-spacing: 0.04em;
        color: var(--text-muted);
      }

      .legend-list {
        flex: 1 1 180px;
        display: flex;
        flex-direction: column;
        gap: 0.5rem;
      }

      .legend-item {
        display: flex;
        align-items: center;
        justify-content: space-between;
        gap: 0.75rem;
        padding: 0.25rem 0.45rem;
        border-radius: 6px;
        font-size: 0.83rem;
        transition: background-color 0.12s ease;

        &.active {
          background-color: var(--bg-subtle);
        }
      }

      .legend-left {
        display: inline-flex;
        align-items: center;
        gap: 0.5rem;
        color: var(--text-secondary);
      }

      .legend-dot {
        width: 10px;
        height: 10px;
        border-radius: 3px;
        flex-shrink: 0;
      }

      .legend-right {
        display: inline-flex;
        align-items: baseline;
        gap: 0.3rem;
        font-variant-numeric: tabular-nums;
      }

      .legend-pct {
        font-size: 0.76rem;
        color: var(--text-muted);
      }
    `,
  ],
})
export class DonutChartComponent {
  readonly segments = input.required<ChartSegment[]>();
  readonly centerLabel = input<string>('Total');
  readonly emptyMessage = input<string>('No records available yet.');
  readonly ariaLabel = input<string>('Distribution chart');

  readonly hovered = signal<string | null>(null);

  readonly total = computed(() =>
    this.segments().reduce((acc, s) => acc + Math.max(0, s.value), 0),
  );

  readonly arcs = computed<ComputedArc[]>(() => {
    const sum = this.total();
    if (sum === 0) return [];
    const circumference = 2 * Math.PI * 44; // ~276.46
    let offset = 0;

    return this.segments().map((s) => {
      const val = Math.max(0, s.value);
      const frac = val / sum;
      const segLen = frac * circumference;
      const arc: ComputedArc = {
        label: s.label,
        value: val,
        color: s.color,
        percent: Math.round(frac * 100),
        dashArray: `${segLen} ${circumference - segLen}`,
        dashOffset: -offset,
      };
      offset += segLen;
      return arc;
    });
  });
}
