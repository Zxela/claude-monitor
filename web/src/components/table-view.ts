// web/src/components/table-view.ts
import type { Session } from '../types';
import { state, subscribe, update } from '../state';
import {
  sessionDisplayName,
  formatDurationSecs,
  escapeHtml,
  escapeAttr,
} from '../utils';
import { isOver, showsStatus } from '../attention';
import '../styles/views.css';

type SortKey =
  | 'name'
  | 'status'
  | 'cost'
  | 'tokens'
  | 'messages'
  | 'errors'
  | 'duration'
  | 'lastActive';
type SortDir = 'asc' | 'desc';

let container: HTMLElement | null = null;
let tableEl: HTMLElement | null = null;
let sortKey: SortKey = 'lastActive';
let sortDir: SortDir = 'desc';
let pendingRender: ReturnType<typeof setTimeout> | null = null;

export function render(mount: HTMLElement): void {
  container = mount;
  subscribe((_s, changed) => {
    if (
      changed.has('view') ||
      changed.has('grouped') ||
      changed.has('selectedSessionId')
    ) {
      renderTable();
    } else if (changed.has('sessions') && state.view === 'table') {
      // Every WebSocket event touches 'sessions'; batch those into at most
      // one rebuild a second.
      if (pendingRender === null) {
        pendingRender = setTimeout(() => {
          pendingRender = null;
          renderTable();
        }, 1000);
      }
    }
  });
  renderTable();
}

function getAllSessions(): Session[] {
  const g = state.grouped;
  if (!g) return [];
  return [
    ...g.active,
    ...g.lastHour,
    ...g.today,
    ...g.yesterday,
    ...g.thisWeek,
    ...g.older,
  ].filter((s) => !s.parentId); // top-level only
}

// Duration in seconds, measured startedAt -> lastActive (matching session cards
// and the History view), not startedAt -> now. Returns null for sessions with a
// missing/invalid startedAt (e.g. the Go zero-time sentinel "0001-01-01"), which
// would otherwise render as garbage like "17754383h3m".
function sessionDurationSecs(s: Session): number | null {
  if (!s.startedAt) return null;
  const startMs = new Date(s.startedAt).getTime();
  if (!Number.isFinite(startMs) || startMs <= 0) return null;
  const endRaw = s.lastActive ? new Date(s.lastActive).getTime() : Date.now();
  const endMs = Number.isFinite(endRaw) && endRaw > 0 ? endRaw : Date.now();
  return Math.max(0, (endMs - startMs) / 1000);
}

function sortSessions(sessions: Session[]): Session[] {
  return [...sessions].sort((a, b) => {
    let cmp = 0;
    switch (sortKey) {
      case 'name':
        cmp = sessionDisplayName(a).localeCompare(sessionDisplayName(b));
        break;
      case 'status':
        cmp = (a.isActive ? 0 : 1) - (b.isActive ? 0 : 1);
        break;
      case 'cost':
        cmp = a.totalCost - b.totalCost;
        break;
      case 'tokens':
        cmp = a.inputTokens + a.outputTokens - (b.inputTokens + b.outputTokens);
        break;
      case 'messages':
        cmp = a.messageCount - b.messageCount;
        break;
      case 'errors':
        cmp = a.errorCount - b.errorCount;
        break;
      case 'duration': {
        // Invalid/zero-time sessions sort to one consistent end.
        const dA = sessionDurationSecs(a) ?? -Infinity;
        const dB = sessionDurationSecs(b) ?? -Infinity;
        cmp = dA - dB;
        break;
      }
      case 'lastActive':
        cmp =
          new Date(a.lastActive).getTime() - new Date(b.lastActive).getTime();
        break;
    }
    return sortDir === 'asc' ? cmp : -cmp;
  });
}

function handleSort(key: SortKey): void {
  if (sortKey === key) {
    sortDir = sortDir === 'asc' ? 'desc' : 'asc';
  } else {
    sortKey = key;
    sortDir = 'desc';
  }
  renderTable();
}

function renderTable(): void {
  if (!container) return;

  if (state.view !== 'table') {
    if (tableEl) {
      tableEl.style.display = 'none';
    }
    return;
  }

  if (!tableEl) {
    tableEl = document.createElement('div');
    tableEl.className = 'table-view';
  }
  // Take over the shared #feed-mount. Two cases are handled together:
  //   - tableEl was detached, because the feed panel wipes #feed-mount when it
  //     renders (without this the table stays permanently blank after
  //     navigating away and back);
  //   - the mount still holds another view's DOM, because graph/feed/timeline/
  //     history leave theirs behind on exit. A stale full-height sibling would
  //     otherwise sit above the table and push it below the fold.
  // Clearing makes the table the sole occupant. No-op once it already is.
  if (
    tableEl.parentElement !== container ||
    container.childElementCount !== 1
  ) {
    container.innerHTML = '';
    container.appendChild(tableEl);
  }

  tableEl.style.display = 'flex';
  tableEl.style.flexDirection = 'column';

  const sessions = sortSessions(getAllSessions());

  // Every rebuild replaces the focused header or row, so find it again after.
  const focused = tableEl.contains(document.activeElement)
    ? (document.activeElement as HTMLElement)
    : null;
  const focusedSort = focused?.dataset.sort;
  const focusedRow = focused?.dataset.sessionId;

  const cols: { key: SortKey; label: string; align?: string }[] = [
    { key: 'name', label: 'SESSION' },
    { key: 'status', label: 'STATUS' },
    { key: 'cost', label: 'COST', align: 'right' },
    { key: 'tokens', label: 'TOKENS', align: 'right' },
    { key: 'messages', label: 'MSGS', align: 'right' },
    { key: 'errors', label: 'ERRORS', align: 'right' },
    { key: 'duration', label: 'DURATION', align: 'right' },
    { key: 'lastActive', label: 'LAST ACTIVE', align: 'right' },
  ];

  const arrowFor = (key: SortKey): string => {
    if (sortKey !== key)
      return '<span style="color:var(--text-dim);opacity:0.4">⇅</span>';
    return sortDir === 'asc'
      ? '<span style="color:var(--cyan)">↑</span>'
      : '<span style="color:var(--cyan)">↓</span>';
  };

  const headerCells = cols
    .map(
      (c) =>
        `<th data-sort="${c.key}" style="text-align:${c.align ?? 'left'};cursor:pointer;user-select:none;padding:6px 10px;border-bottom:1px solid var(--border);color:var(--text-dim);font-size:var(--fs-base);font-weight:var(--fw-bold);letter-spacing:var(--tracking-label);white-space:nowrap">
          ${c.label} ${arrowFor(c.key)}
        </th>`,
    )
    .join('');

  const rowsHtml = sessions
    .map((s) => {
      const name = sessionDisplayName(s);
      const totalTokens = s.inputTokens + s.outputTokens;
      const durSecs = sessionDurationSecs(s);
      const duration = durSecs === null ? '—' : formatDurationSecs(durSecs);
      const lastActive = new Date(s.lastActive).toLocaleTimeString([], {
        hour: '2-digit',
        minute: '2-digit',
      });
      const statusColor = showsStatus(s)
        ? s.status === 'thinking'
          ? 'var(--cyan)'
          : s.status === 'tool_use'
            ? 'var(--yellow)'
            : 'var(--green)'
        : 'var(--text-dim)';
      const statusLabel =
        showsStatus(s) || isOver(s)
          ? s.status.toUpperCase().replace('_', ' ')
          : 'IDLE';
      const isSelected = state.selectedSessionId === s.id;

      return `<tr data-session-id="${escapeAttr(s.id)}" style="cursor:pointer;background:${isSelected ? 'var(--bg-hover)' : 'transparent'};border-left:${isSelected ? '2px solid var(--cyan)' : '2px solid transparent'}">
        <td style="padding:5px 10px;font-size:var(--fs-lg);font-weight:var(--fw-medium);max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" title="${escapeAttr(name)}">${escapeHtml(name)}</td>
        <td style="padding:5px 10px;font-size:var(--fs-sm);color:${statusColor}">${statusLabel}</td>
        <td style="padding:5px 10px;font-size:var(--fs-base);font-weight:var(--fw-medium);text-align:right;color:${s.totalCost > 0.1 ? 'var(--yellow)' : 'var(--text)'}">$${s.totalCost.toFixed(4)}</td>
        <td style="padding:5px 10px;font-size:var(--fs-base);text-align:right;color:var(--text-dim)">${totalTokens.toLocaleString()}</td>
        <td style="padding:5px 10px;font-size:var(--fs-base);text-align:right">${s.messageCount}</td>
        <td style="padding:5px 10px;font-size:var(--fs-base);text-align:right;color:${s.errorCount > 0 ? 'var(--red)' : 'var(--text-dim)'}">${s.errorCount || '—'}</td>
        <td style="padding:5px 10px;font-size:var(--fs-base);text-align:right;color:var(--text-dim)">${duration}</td>
        <td style="padding:5px 10px;font-size:var(--fs-base);text-align:right;color:var(--text-dim)">${lastActive}</td>
      </tr>`;
    })
    .join('');

  const prevScroller = tableEl.querySelector('.table-scroll');
  const prevTop = prevScroller?.scrollTop ?? 0;
  const prevLeft = prevScroller?.scrollLeft ?? 0;
  tableEl.innerHTML = `
    <div style="display:flex;align-items:center;justify-content:space-between;padding:8px 10px;border-bottom:1px solid var(--border)">
      <span style="color:var(--cyan);font-size:var(--fs-base);letter-spacing:var(--tracking-label)">TABLE VIEW</span>
      <span style="color:var(--text-dim);font-size:var(--fs-sm)">${sessions.length} session${sessions.length !== 1 ? 's' : ''}</span>
    </div>
    <div class="table-scroll" style="overflow:auto;flex:1">
      <table style="width:100%;border-collapse:collapse;font-family:var(--font-mono)">
        <thead>
          <tr>${headerCells}</tr>
        </thead>
        <tbody>${rowsHtml}</tbody>
      </table>
    </div>
  `;

  const scroller = tableEl.querySelector('.table-scroll')!;
  scroller.scrollTop = prevTop;
  scroller.scrollLeft = prevLeft;

  // Sort header click handlers
  tableEl.querySelectorAll<HTMLElement>('th[data-sort]').forEach((th) => {
    th.setAttribute('tabindex', '0');
    th.setAttribute(
      'aria-sort',
      sortKey !== th.dataset.sort
        ? 'none'
        : sortDir === 'asc'
          ? 'ascending'
          : 'descending',
    );
    th.addEventListener('click', () => handleSort(th.dataset.sort as SortKey));
    th.addEventListener('keydown', (e) => {
      if (e.key === 'Enter' || e.key === ' ') {
        e.preventDefault();
        handleSort(th.dataset.sort as SortKey);
      }
    });
    if (th.dataset.sort === focusedSort) th.focus({ preventScroll: true });
    th.addEventListener('mouseenter', () => {
      th.style.color = 'var(--text)';
    });
    th.addEventListener('mouseleave', () => {
      th.style.color =
        sortKey === th.dataset.sort ? 'var(--cyan)' : 'var(--text-dim)';
    });
  });

  // Row click: select session
  tableEl
    .querySelectorAll<HTMLElement>('tr[data-session-id]')
    .forEach((row) => {
      row.addEventListener('mouseenter', () => {
        if (state.selectedSessionId !== row.dataset.sessionId) {
          row.style.background = 'var(--bg-hover)';
        }
      });
      row.addEventListener('mouseleave', () => {
        if (state.selectedSessionId !== row.dataset.sessionId) {
          row.style.background = 'transparent';
        }
      });
      row.addEventListener('click', () => {
        const sid = row.dataset.sessionId!;
        update({
          selectedSessionId: state.selectedSessionId === sid ? null : sid,
          view: 'list',
        });
      });
      row.setAttribute('tabindex', '0');
      row.addEventListener('keydown', (e) => {
        if (e.key === 'Enter' || e.key === ' ') {
          e.preventDefault();
          update({ selectedSessionId: row.dataset.sessionId!, view: 'list' });
        }
      });
      if (row.dataset.sessionId === focusedRow)
        row.focus({ preventScroll: true });
    });
}
