import {
  describe,
  it,
  expect,
  vi,
  beforeAll,
  beforeEach,
  afterEach,
} from 'vitest';
import type { Event } from '../types';
import type { CombinedSearchResult } from '../api';

interface Request {
  query: string;
  resolve: (v: CombinedSearchResult) => void;
  reject: (e: unknown) => void;
}
const requests: Request[] = [];

vi.mock('../api', () => ({
  fetchStats: () => new Promise(() => {}),
  fetchSearchCombined: (query: string) =>
    new Promise((resolve, reject) => requests.push({ query, resolve, reject })),
}));
vi.mock('./cost-breakdown', () => ({ toggle: () => {} }));
vi.mock('../attention', () => ({ getAttentionCount: () => 0 }));

import { render as renderTopbar } from './topbar';
import { render as renderSearch } from './search';
import { state, update } from '../state';

const found = (text: string, searchedFull = false): CombinedSearchResult => ({
  results: [
    {
      id: 1,
      sessionId: 'a',
      role: 'user',
      contentPreview: text,
      timestamp: '2024-01-01T00:00:00Z',
    } as Event,
  ],
  meta: { searchedFull },
});

const flush = () => vi.advanceTimersByTimeAsync(0);

let input: HTMLInputElement;
let dropdown: HTMLElement;

const type = (text: string) => {
  input.value = text;
  input.dispatchEvent(new window.Event('input', { bubbles: true }));
};

const search = async (text: string): Promise<Request> => {
  type(text);
  await vi.advanceTimersByTimeAsync(300);
  const request = requests[requests.length - 1];
  expect(request?.query).toBe(text);
  return request;
};

const isHidden = () => dropdown.classList.contains('search-dropdown-hidden');

const snapshot = () => ({
  results: state.searchResults,
  loading: state.searchLoading,
  error: state.searchError,
  full: state.searchedFull,
  html: dropdown.innerHTML,
});

const settlements: [string, (r: Request) => void][] = [
  ['succeeds', (r) => r.resolve(found('stale', true))],
  ['fails', (r) => r.reject(new Error('stale'))],
];

const clearings: [string, () => void][] = [
  ['deleting the text', () => type('')],
  [
    'pressing Escape',
    () =>
      input.dispatchEvent(
        new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }),
      ),
  ],
  ['clicking outside', () => document.body.click()],
  [
    'choosing a result',
    () => {
      // Results only show between searches, so put one up while this one is pending.
      update({ searchResults: found('pick me').results, searchLoading: false });
      dropdown.querySelector<HTMLElement>('[role="option"]')!.click();
    },
  ],
];

describe('search ordering and clearing', () => {
  beforeAll(() => {
    Element.prototype.scrollIntoView = () => {};
    renderTopbar(document.body);
    renderSearch(document.querySelector<HTMLElement>('.search-box')!);
    input = document.querySelector<HTMLInputElement>('[data-search]')!;
    dropdown = document.getElementById('search-results')!;
  });

  beforeEach(() => {
    vi.useFakeTimers();
    vi.spyOn(console, 'error').mockImplementation(() => {});
    requests.length = 0;
    input.value = '';
    update({
      searchQuery: '',
      searchOpen: false,
      searchResults: [],
      searchLoading: false,
      searchError: false,
      searchedFull: false,
    });
  });

  afterEach(() => {
    vi.clearAllTimers();
    vi.useRealTimers();
    vi.restoreAllMocks();
  });

  it.each(settlements)(
    'keeps the newer results when an older search %s last',
    async (_name, settle) => {
      const fo = await search('fo');
      const foo = await search('foo');
      foo.resolve(found('foo result'));
      await flush();
      const before = snapshot();
      expect(dropdown.textContent).toContain('foo result');

      settle(fo);
      await flush();
      expect(snapshot()).toEqual(before);
    },
  );

  it.each(settlements)(
    'keeps loading when an older search %s before the newer one starts or finishes',
    async (_name, settle) => {
      const first = await search('f');
      const second = await search('fo');
      settle(first);
      await flush();
      expect(dropdown.textContent).toBe('Searching...');

      type('foo');
      settle(second);
      await flush();
      expect(requests).toHaveLength(2);
      expect(state.searchLoading).toBe(true);
      expect(state.searchResults).toEqual([]);
      expect(state.searchError).toBe(false);
      expect(dropdown.textContent).toBe('Searching...');
    },
  );

  it.each(clearings)(
    'sends no request when cleared by %s before the search starts',
    async (_name, clear) => {
      type('foo');
      await vi.advanceTimersByTimeAsync(299);
      clear();
      await vi.advanceTimersByTimeAsync(1000);
      expect(requests).toHaveLength(0);
      expect(input.value).toBe('');
      expect(state.searchLoading).toBe(false);
      expect(isHidden()).toBe(true);
    },
  );

  describe.each(clearings)('cleared by %s during a search', (_name, clear) => {
    it.each(settlements)('ignores it when it %s', async (_name, settle) => {
      const foo = await search('foo');
      clear();
      const before = snapshot();
      expect(input.value).toBe('');
      expect(before.loading).toBe(false);

      settle(foo);
      await flush();
      expect(snapshot()).toEqual(before);
      expect(isHidden()).toBe(true);
    });
  });

  it('runs the same text again after clearing', async () => {
    const ignored = await search('foo');
    type('');
    const again = await search('foo');
    expect(requests).toHaveLength(2);

    ignored.resolve(found('stale'));
    await flush();
    expect(dropdown.textContent).toBe('Searching...');

    again.resolve(found('foo result'));
    await flush();
    expect(isHidden()).toBe(false);
    expect(dropdown.textContent).toContain('foo result');
  });

  it('shows no results and failures of the latest search', async () => {
    type('foo');
    await vi.advanceTimersByTimeAsync(299);
    expect(requests).toHaveLength(0);
    expect(dropdown.textContent).toBe('Searching...');
    await vi.advanceTimersByTimeAsync(1);
    requests[0].resolve({ results: [], meta: { searchedFull: true } });
    await flush();
    expect(dropdown.textContent).toBe('No results for "foo" (full scan)');

    (await search('bar')).reject(new Error('down'));
    await flush();
    expect(dropdown.textContent).toContain('Search failed');
    expect(state.searchLoading).toBe(false);
  });
});
