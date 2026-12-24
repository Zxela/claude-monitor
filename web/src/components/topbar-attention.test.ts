import { describe, it, expect, vi } from 'vitest';
import { render } from './topbar';
import { updateSession } from '../state';
import type { Session } from '../types';

vi.mock('../api', () => ({ fetchStats: () => new Promise(() => {}) }));

describe('topbar attention badge', () => {
  it('drops a Session when an update reports it ended', () => {
    const mount = document.createElement('div');
    render(mount);
    const badge = () => mount.querySelector('[data-view="graph"]')!.textContent;
    const awaiting = {
      id: 'a',
      status: 'awaiting_user',
      isActive: false,
      needsAttention: true,
      errorCount: 2,
    } as Session;

    updateSession(awaiting);
    expect(badge()).toBe('GRAPH (1)');
    updateSession({ ...awaiting, status: 'ended', needsAttention: false });
    expect(badge()).toBe('GRAPH');
  });
});
