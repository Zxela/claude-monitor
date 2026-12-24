import { afterEach, beforeEach, describe, it, expect, vi } from 'vitest';
import type { Session } from '../types';

const session = (id: string, over: Partial<Session> = {}) =>
  ({
    id,
    sessionName: id,
    totalCost: 0,
    inputTokens: 0,
    outputTokens: 0,
    cacheReadTokens: 0,
    cacheCreationTokens: 0,
    messageCount: 0,
    eventCount: 0,
    lastActive: '2024-01-01T00:00:00Z',
    isActive: false,
    startedAt: '2024-01-01T00:00:00Z',
    status: 'idle',
    costRate: 0,
    errorCount: 0,
    taskDescription: '',
    ...over,
  }) as Session;

describe('table view live updates', () => {
  let mount: HTMLElement;
  let updateSession: (s: Session) => void;

  const row = (id: string) =>
    mount.querySelector<HTMLElement>(`tr[data-session-id="${id}"]`);
  const th = (key: string) =>
    mount.querySelector<HTMLElement>(`th[data-sort="${key}"]`)!;
  const scroller = () => mount.querySelector<HTMLElement>('.table-scroll')!;
  const rowIds = () =>
    [...mount.querySelectorAll<HTMLElement>('tbody tr')].map(
      (r) => r.dataset.sessionId,
    );
  const cells = (id: string) =>
    [...(row(id)?.querySelectorAll('td') ?? [])].map((td) => td.textContent);
  const nextRedraw = () => vi.advanceTimersByTime(1000);

  beforeEach(async () => {
    vi.useFakeTimers();
    vi.resetModules();
    const st = await import('../state');
    const { render } = await import('./table-view');
    updateSession = st.updateSession;
    mount = document.createElement('div');
    document.body.appendChild(mount);

    // Loads the page the way main.ts does.
    const loaded = [
      session('a', { totalCost: 1 }),
      session('b', { totalCost: 2 }),
      session('loaded-child', { parentId: 'a' }),
    ];
    for (const s of loaded) st.state.sessions.set(s.id, s);
    st.update({
      view: 'table',
      grouped: {
        active: [],
        lastHour: loaded,
        today: [],
        yesterday: [],
        thisWeek: [],
        older: [],
      },
    });
    render(mount);
  });

  afterEach(() => {
    mount.remove();
    vi.useRealTimers();
  });

  it('lists each loaded top-level session once', () => {
    updateSession(session('a', { totalCost: 1 }));
    nextRedraw();
    expect(rowIds().sort()).toEqual(['a', 'b']);
    expect(mount.textContent).toContain('2 sessions');
  });

  it('adds a new top-level session and counts it', () => {
    updateSession(session('new'));
    nextRedraw();
    expect(rowIds().sort()).toEqual(['a', 'b', 'new']);
    expect(mount.textContent).toContain('3 sessions');
  });

  it('shows changes to a listed session', () => {
    const lastActive = '2024-01-01T02:05:00Z';
    updateSession(
      session('a', {
        sessionName: 'renamed',
        status: 'thinking',
        isActive: true,
        totalCost: 5,
        inputTokens: 300,
        outputTokens: 45,
        messageCount: 7,
        errorCount: 3,
        lastActive,
      }),
    );
    nextRedraw();
    expect(cells('a')).toEqual([
      'renamed',
      'THINKING',
      '$5.0000',
      '345',
      '7',
      '3',
      '2h5m',
      new Date(lastActive).toLocaleTimeString([], {
        hour: '2-digit',
        minute: '2-digit',
      }),
    ]);
  });

  it('leaves out child sessions, including one that gains a parent', () => {
    updateSession(session('new'));
    updateSession(session('live-child', { parentId: 'a' }));
    updateSession(session('b', { parentId: 'a' }));
    nextRedraw();
    expect(rowIds().sort()).toEqual(['a', 'new']);
    expect(mount.textContent).toContain('2 sessions');
  });

  it('places live updates by the chosen sort', () => {
    th('cost').click();
    updateSession(session('new', { totalCost: 1.5 }));
    nextRedraw();
    expect(rowIds()).toEqual(['b', 'new', 'a']);

    th('cost').click();
    updateSession(session('a', { totalCost: 9 }));
    nextRedraw();
    expect(rowIds()).toEqual(['new', 'b', 'a']);
    expect(th('cost').getAttribute('aria-sort')).toBe('ascending');
  });

  it('keeps scroll position and focus when the focused row moves', () => {
    th('cost').click();
    expect(rowIds()).toEqual(['b', 'a']);
    row('a')!.focus();
    scroller().scrollTop = 120;
    scroller().scrollLeft = 80;

    updateSession(session('a', { totalCost: 9 }));
    nextRedraw();
    expect(rowIds()).toEqual(['a', 'b']);
    expect(document.activeElement).toBe(row('a'));
    expect(scroller().scrollTop).toBe(120);
    expect(scroller().scrollLeft).toBe(80);

    th('cost').focus();
    updateSession(session('new'));
    nextRedraw();
    expect(rowIds()).toEqual(['a', 'b', 'new']);
    expect(document.activeElement).toBe(th('cost'));
  });

  it('redraws a burst of updates once', () => {
    const first = mount.querySelector('table');
    for (let i = 1; i <= 5; i++) updateSession(session('a', { totalCost: i }));
    vi.advanceTimersByTime(999);
    expect(mount.querySelector('table')).toBe(first);
    vi.advanceTimersByTime(1);
    const second = mount.querySelector('table');
    expect(second).not.toBe(first);
    expect(cells('a')[2]).toBe('$5.0000');
    vi.advanceTimersByTime(5000);
    expect(mount.querySelector('table')).toBe(second);
  });
});
