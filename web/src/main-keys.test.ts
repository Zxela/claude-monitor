import { describe, it, expect, vi, beforeAll, beforeEach } from 'vitest';
import type { Session } from './types';

vi.mock('./ws', () => ({ connect: vi.fn(), onMessage: vi.fn() }));
vi.mock('./components/replay', async (importOriginal) => ({
  ...(await importOriginal<typeof import('./components/replay')>()),
  togglePlay: vi.fn(),
  restart: vi.fn(),
}));

import { state, update } from './state';
import { restart, togglePlay } from './components/replay';
import {
  dismiss as dismissCostBreakdown,
  toggle as toggleCostBreakdown,
} from './components/cost-breakdown';
import { dismiss as dismissBudget } from './components/budget-popover';

const session = (id: string, minsAgo: number) =>
  ({
    id,
    totalCost: 1,
    inputTokens: 10,
    outputTokens: 10,
    cacheReadTokens: 0,
    cacheCreationTokens: 0,
    messageCount: 5,
    eventCount: 5,
    lastActive: new Date(Date.now() - minsAgo * 60_000).toISOString(),
    isActive: false,
    startedAt: new Date(Date.now() - 3600_000).toISOString(),
    status: 'idle',
    costRate: 0,
    errorCount: 0,
    taskDescription: '',
  }) as Session;

const key = (el: Element, k: string, init: KeyboardEventInit = {}) => {
  const e = new KeyboardEvent('keydown', {
    ...init,
    key: k,
    bubbles: true,
    cancelable: true,
  });
  el.dispatchEvent(e);
  return e;
};

const card = (id: string) =>
  document.querySelector<HTMLElement>(
    `#sessions-mount [data-session-id="${id}"]`,
  )!;

beforeAll(async () => {
  globalThis.fetch = vi.fn(() => new Promise<Response>(() => {}));
  HTMLCanvasElement.prototype.getContext = (() =>
    null) as unknown as HTMLCanvasElement['getContext'];
  Element.prototype.scrollIntoView = () => {};
  document.body.innerHTML = `
    <div id="app">
      <header id="topbar-mount"></header>
      <nav id="sessions-mount"></nav>
      <main id="feed-mount"></main>
      <span id="conn-dot"></span><span id="conn-indicator"></span>
      <span id="sb-host"></span><span id="sb-events"></span>
      <span id="sb-version"></span>
    </div>`;
  await import('./main');
  for (const s of [session('a', 1), session('b', 2), session('c', 3)])
    state.sessions.set(s.id, s);
  update({ renderVersion: state.renderVersion + 1 });
});

describe('global arrow keys', () => {
  it('leaves arrows alone outside the session list', () => {
    expect(key(document.body, 'ArrowDown').defaultPrevented).toBe(false);
    expect(key(document.body, 'ArrowUp').defaultPrevented).toBe(false);
    const scroller = document.createElement('div');
    document.getElementById('feed-mount')!.appendChild(scroller);
    expect(key(scroller, 'ArrowDown').defaultPrevented).toBe(false);
    expect(state.focusedSessionId).toBeNull();
  });

  it('moves focus between sidebar cards', () => {
    card('a').focus();
    expect(key(card('a'), 'ArrowDown').defaultPrevented).toBe(true);
    expect(state.focusedSessionId).toBe('b');
    expect(document.activeElement).toBe(card('b'));
    key(card('b'), 'ArrowUp');
    expect(document.activeElement).toBe(card('a'));
  });

  it('selects a card once on Enter', () => {
    update({ selectedSessionId: null, focusedSessionId: 'a' });
    card('a').focus();
    key(card('a'), 'Enter');
    expect(state.selectedSessionId).toBe('a');
    expect(document.activeElement).toBe(card('a'));
  });

  it('keeps arrow navigation working after the list rebuilds', () => {
    card('b').focus();
    update({ renderVersion: state.renderVersion + 1 });
    expect(document.activeElement).toBe(card('b'));
    key(card('b'), 'ArrowDown');
    expect(document.activeElement).toBe(card('c'));
  });

  it('skips cards in collapsed time groups', () => {
    const active = { ...session('z', 0), isActive: true };
    state.sessions.set('z', active);
    state.sessions.set('d', session('d', 60 * 24 * 30));
    update({ selectedSessionId: null });
    document
      .querySelector<HTMLElement>('#sessions-mount [data-filter="all"]')!
      .click();
    const header = (label: string) =>
      Array.from(
        document.querySelectorAll<HTMLElement>(
          '#sessions-mount .time-group-header',
        ),
      ).find((h) => h.textContent?.startsWith(label))!;
    header('LAST HOUR').click();
    header('OLDER').click();

    card('z').focus();
    key(card('z'), 'ArrowDown');
    expect(state.focusedSessionId).toBe('d');
    expect(document.activeElement).toBe(card('d'));
    key(card('d'), 'ArrowUp');
    expect(state.focusedSessionId).toBe('z');
  });
});

describe('global shortcuts and modifier keys', () => {
  const body = document.body;
  const help = () => document.querySelector('.help-overlay');

  beforeEach(() => {
    vi.mocked(togglePlay).mockClear();
    vi.mocked(restart).mockClear();
    dismissCostBreakdown();
    dismissBudget();
    state.sessions.set('a', { ...session('a', 1), children: ['kid'] });
    state.sessions.set('b', session('b', 2));
    state.sessions.set('c', session('c', 3));
    update({
      view: 'list',
      replaySessionId: null,
      selectedSessionId: null,
      focusedSessionId: null,
      searchOpen: false,
      collapsedSubagents: new Set(),
      stats: {
        totalCost: 1,
        inputTokens: 1,
        outputTokens: 1,
        cacheReadTokens: 0,
        cacheCreationTokens: 0,
        sessionCount: 1,
        agentCount: 0,
        activeSessions: 0,
        cacheHitPct: 0,
        costRate: 0,
        costByModel: {},
        costByRepo: {},
      },
      renderVersion: state.renderVersion + 1,
    });
  });

  // Opening either popover closes the other.
  const popovers = [
    {
      name: 'cost breakdown',
      find: () => document.querySelector('.cost-breakdown'),
      open: () => {
        const getContext = vi
          .spyOn(HTMLCanvasElement.prototype, 'getContext')
          .mockReturnValue({
            beginPath: () => {},
            arc: () => {},
            fill: () => {},
            fillText: () => {},
          } as unknown as RenderingContext);
        toggleCostBreakdown(
          document.querySelector<HTMLElement>('[data-stat="cost"]')!,
        );
        getContext.mockRestore();
      },
    },
    {
      name: 'budget popover',
      find: () => document.querySelector('.burn-rate-panel'),
      open: () => document.querySelector<HTMLElement>('.budget-gear')!.click(),
    },
  ];

  describe.each(['metaKey', 'ctrlKey', 'altKey'] as const)('%s', (mod) => {
    const held = { [mod]: true };

    it.each(['g', 'h', 'a', 't'])('does not change the view on %s', (k) => {
      expect(key(body, k, held).defaultPrevented).toBe(false);
      expect(state.view).toBe('list');
    });

    it('does not control a replay', () => {
      update({ replaySessionId: 'b' });
      expect(key(body, ' ', held).defaultPrevented).toBe(false);
      key(body, 'r', held);
      key(body, 'R', held);
      expect(togglePlay).not.toHaveBeenCalled();
      expect(restart).not.toHaveBeenCalled();
    });

    it('does not toggle help', () => {
      key(body, '?', held);
      const opened = help();
      if (opened) key(body, '?');
      expect(opened).toBeNull();
    });

    it.each(popovers)('does not dismiss the $name on Escape', (popover) => {
      popover.open();
      expect(popover.find()).not.toBeNull();
      key(body, 'Escape', held);
      expect(popover.find()).not.toBeNull();
    });

    it('does not deselect or close search on Escape', () => {
      update({ selectedSessionId: 'b', searchOpen: true });
      key(body, 'Escape', held);
      expect(state.selectedSessionId).toBe('b');
      expect(state.searchOpen).toBe(true);
    });

    it.each(['ArrowUp', 'ArrowDown'])(
      'does not move session focus on %s',
      (k) => {
        card('b').focus();
        const before = state.focusedSessionId;
        expect(key(card('b'), k, held).defaultPrevented).toBe(false);
        expect(state.focusedSessionId).toBe(before);
        expect(document.activeElement).toBe(card('b'));
      },
    );

    it.each(['Enter', 'ArrowLeft', 'ArrowRight'])(
      'does not select or collapse on %s',
      (k) => {
        update({ focusedSessionId: 'b' });
        key(body, k, held);
        expect(state.selectedSessionId).toBeNull();

        const collapsed = new Set(k === 'ArrowRight' ? ['a'] : []);
        update({ focusedSessionId: 'a', collapsedSubagents: collapsed });
        key(body, k, held);
        expect(state.selectedSessionId).toBeNull();
        expect(state.collapsedSubagents).toEqual(collapsed);
      },
    );
  });

  it('still runs shortcuts without a modifier', () => {
    for (const [k, view] of [
      ['g', 'graph'],
      ['h', 'history'],
      ['a', 'analytics'],
      ['t', 'table'],
    ]) {
      key(body, k);
      expect(state.view).toBe(view);
    }
    key(body, 't');
    expect(state.view).toBe('list');

    update({ replaySessionId: 'b' });
    expect(key(body, ' ').defaultPrevented).toBe(true);
    expect(togglePlay).toHaveBeenCalledOnce();
    key(body, 'r');
    expect(restart).toHaveBeenCalledOnce();
    update({ replaySessionId: null });

    for (const popover of popovers) {
      popover.open();
      expect(popover.find()).not.toBeNull();
      key(body, 'Escape');
      expect(popover.find()).toBeNull();
    }
    update({ selectedSessionId: 'b', searchOpen: true });
    key(body, 'Escape');
    expect(state.selectedSessionId).toBeNull();
    expect(state.searchOpen).toBe(false);

    update({ focusedSessionId: 'a' });
    key(body, 'ArrowLeft');
    expect(state.collapsedSubagents.has('a')).toBe(true);
    key(body, 'ArrowRight');
    expect(state.collapsedSubagents.has('a')).toBe(false);
    key(body, 'Enter');
    expect(state.selectedSessionId).toBe('a');
  });

  it('allows Shift', () => {
    key(body, '?', { shiftKey: true });
    expect(help()).not.toBeNull();
    key(body, '?', { shiftKey: true });
    expect(help()).toBeNull();

    update({ replaySessionId: 'b' });
    key(body, 'R', { shiftKey: true });
    expect(restart).toHaveBeenCalledOnce();
  });
});
