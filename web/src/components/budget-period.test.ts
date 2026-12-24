import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import type { Stats } from '../types';

const mocks = vi.hoisted(() => ({ fetchStats: vi.fn(), notify: vi.fn() }));
vi.mock('../api', () => ({ fetchStats: mocks.fetchStats }));
vi.mock('../notifications', async (importOriginal) => ({
  ...(await importOriginal<typeof import('../notifications')>()),
  notify: mocks.notify,
}));

let spend: Record<string, number>;
let costRate: number;

const stats = (window: string) =>
  ({
    totalCost: spend[window],
    costRate,
    activeSessions: 0,
    cacheHitPct: 0,
  }) as Stats;

const flush = () => vi.advanceTimersByTimeAsync(0);
const poll = () => vi.advanceTimersByTimeAsync(5000);

async function load() {
  vi.resetModules();
  vi.clearAllTimers();
  document.body.innerHTML = '<div id="topbar"></div><div id="app"></div>';
  const { state } = await import('../state');
  const topbar = await import('./topbar');
  const budget = await import('./budget-popover');
  const $ = <T extends HTMLElement = HTMLElement>(sel: string) =>
    document.querySelector<T>(sel)!;
  topbar.render($('#topbar'));
  const cost = $('[data-stat="cost"]');
  budget.render($('.budget-gear'), cost, $('#app'));
  await flush();
  return {
    state,
    $,
    cost,
    banner: $('.budget-banner'),
    warned: () => ({
      banner: !$('.budget-banner').classList.contains('hidden'),
      red: cost.classList.contains('over-budget'),
      notifications: mocks.notify.mock.calls.length,
    }),
    text: (sel: string) => $(sel).textContent!.replace(/\s+/g, ' ').trim(),
    topbarWindow: () => $('.win-btn.active').dataset.window,
    clickTopbar: (window: string) =>
      $(`.win-btn[data-window="${window}"]`).click(),
    pickBudgetPeriod: (window: string) => {
      const select = $<HTMLSelectElement>('.budget-window-select');
      select.value = window;
      select.dispatchEvent(new Event('change'));
    },
  };
}

function save(budget: number, period?: string, topbar?: string) {
  localStorage.setItem('budget', String(budget));
  if (period) localStorage.setItem('budget-window', period);
  if (topbar) localStorage.setItem('claude-monitor-stats-window', topbar);
}

const QUIET = { banner: false, red: false, notifications: 0 };
const WARNED = { banner: true, red: true, notifications: 1 };

beforeEach(() => {
  vi.useFakeTimers();
  localStorage.clear();
  spend = { today: 5, week: 15, month: 50, all: 900 };
  costRate = 0;
  mocks.fetchStats
    .mockReset()
    .mockImplementation(async (window: string) => stats(window));
  mocks.notify.mockReset();
  vi.spyOn(HTMLCanvasElement.prototype, 'getContext').mockReturnValue(null);
});

afterEach(() => {
  vi.clearAllTimers();
  vi.useRealTimers();
});

describe('budget period and top bar period', () => {
  it('does not warn about a daily budget when the top bar shows ALL', async () => {
    save(20, 'today');
    const { clickTopbar, warned, text } = await load();

    clickTopbar('all');
    await poll();

    expect(text('[data-stat="cost"]')).toBe('$900 all time');
    expect(warned()).toEqual(QUIET);
  });

  it('warns about a monthly budget when the top bar shows today', async () => {
    save(20, 'month', 'today');
    const { banner, warned, text } = await load();

    expect(warned()).toEqual(WARNED);
    expect(banner.textContent).toContain('Budget exceeded: $50 / $20');
    expect(mocks.notify).toHaveBeenCalledWith(
      'budget',
      'Budget Exceeded',
      'Total spend $50 exceeds $20',
    );
    expect(text('[data-stat="cost"]')).toBe('$5 today');
  });

  it('keeps a dismissed warning dismissed when the top bar period changes', async () => {
    save(20, 'month', 'today');
    const { banner, clickTopbar, warned } = await load();
    banner.querySelector('button')!.click();

    for (const window of ['all', 'week', 'month', 'today']) {
      clickTopbar(window);
      await poll();
      expect(warned()).toEqual({ banner: false, red: true, notifications: 1 });
    }
  });

  it('bases the panel on the budget period, on opening and on refresh', async () => {
    save(20, 'today', 'all');
    costRate = 0.5;
    const { $, text } = await load();
    $('.budget-gear').click();

    expect($('.burn-rate-budget-fill').style.width).toBe('25%');
    expect(text('.burn-rate-budget-text')).toBe('25% $5.00 / $20');
    expect(text('.burn-rate-depletion')).toBe(
      'Depletes in ~30m at current rate',
    );

    spend.today = 10;
    await poll();
    expect($('.burn-rate-budget-fill').style.width).toBe('50%');
    expect(text('.burn-rate-budget-text')).toBe('50% $10.00 / $20');
    expect(text('.burn-rate-depletion')).toBe(
      'Depletes in ~20m at current rate',
    );
  });

  it('changing the budget period re-checks the budget and leaves the top bar alone', async () => {
    save(20, 'month', 'week');
    costRate = 0.5;
    const { $, banner, pickBudgetPeriod, state, text, topbarWindow, warned } =
      await load();
    banner.querySelector('button')!.click();
    $('.budget-gear').click();
    expect($('.burn-rate-depletion').hidden).toBe(true);

    pickBudgetPeriod('today');
    await flush();
    expect(warned()).toEqual({ banner: false, red: false, notifications: 1 });
    expect(text('.burn-rate-budget-text')).toBe('25% $5.00 / $20');
    expect($('.burn-rate-depletion').hidden).toBe(false);
    expect(text('.burn-rate-depletion')).toBe(
      'Depletes in ~30m at current rate',
    );

    pickBudgetPeriod('all');
    await flush();
    expect(warned()).toEqual({ banner: true, red: true, notifications: 2 });
    expect(banner.textContent).toContain('$900 / $20');

    expect(state.statsWindow).toBe('week');
    expect(topbarWindow()).toBe('week');
    expect(text('[data-stat="cost"]')).toBe('$15 this week');
  });

  it('warns when spend crosses the budget with the panel closed', async () => {
    save(20, 'today', 'all');
    const { warned } = await load();
    expect(warned()).toEqual(QUIET);

    spend.today = 21;
    await poll();
    expect(warned()).toEqual(WARNED);
  });

  it('loads each saved period separately', async () => {
    save(20, 'month', 'week');
    const { $, state, topbarWindow } = await load();
    $('.budget-gear').click();

    expect(state.budgetWindow).toBe('month');
    expect($<HTMLSelectElement>('.budget-window-select').value).toBe('month');
    expect(topbarWindow()).toBe('week');
  });

  it('defaults the budget to Today whatever the top bar shows', async () => {
    save(20, undefined, 'all');
    const { state, topbarWindow, warned } = await load();

    expect(state.budgetWindow).toBe('today');
    expect(topbarWindow()).toBe('all');
    expect(warned()).toEqual(QUIET);
  });

  it('ignores a late response for the previous budget period', async () => {
    save(20, 'today');
    const { $, pickBudgetPeriod, warned, text } = await load();
    $('.budget-gear').click();
    let answerAll = () => {};
    mocks.fetchStats.mockImplementation((window: string) =>
      window === 'all'
        ? new Promise((resolve) => {
            answerAll = () => resolve(stats('all'));
          })
        : Promise.resolve(stats(window)),
    );

    pickBudgetPeriod('all');
    await flush();
    expect(warned()).toEqual(QUIET);
    expect($('.burn-rate-budget').style.visibility).toBe('hidden');

    pickBudgetPeriod('week');
    await flush();
    answerAll();
    await flush();
    expect(warned()).toEqual(QUIET);
    expect(text('.burn-rate-budget-text')).toBe('75% $15.00 / $20');
  });

  it('keeps the warning when a refresh fails, and ignores an outdated one', async () => {
    save(20, 'month');
    const { banner, warned } = await load();
    mocks.fetchStats.mockRejectedValue(new Error('down'));
    await poll();
    expect(warned()).toEqual(WARNED);

    let answerSlow = () => {};
    mocks.fetchStats.mockImplementation((window: string) =>
      window === 'month'
        ? new Promise((resolve) => {
            answerSlow = () => resolve({ ...stats('month'), totalCost: 1 });
          })
        : Promise.resolve(stats(window)),
    );
    await poll();
    const answerFirst = answerSlow;
    mocks.fetchStats.mockImplementation(async (w: string) => stats(w));
    spend.month = 60;
    await poll();
    answerFirst();
    await flush();
    expect(warned()).toEqual(WARNED);
    expect(banner.textContent).toContain('$60 / $20');
  });
});
