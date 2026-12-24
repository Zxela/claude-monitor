import { describe, it, expect } from 'vitest';
import { getAttentionCount, needsAttention } from './attention';
import { state } from './state';
import type { Session } from './types';

const session = (over: Partial<Session>): Session =>
  ({
    id: 's',
    status: 'idle',
    needsAttention: false,
    errorCount: 0,
    ...over,
  }) as Session;

describe('needsAttention', () => {
  it('follows the server flag rather than the status string', () => {
    expect(
      needsAttention(
        session({ needsAttention: true, status: 'awaiting_user' }),
      ),
    ).toBe(true);
    expect(needsAttention(session({ status: 'awaiting_user' }))).toBe(false);
  });

  it('flags errors the viewer has not seen', () => {
    expect(needsAttention(session({ errorCount: 1 }))).toBe(true);
  });

  it.each(['ended', 'abandoned'] as const)(
    'never flags an %s Session, even with unseen errors',
    (status) => {
      expect(needsAttention(session({ status, errorCount: 1 }))).toBe(false);
    },
  );
});

describe('getAttentionCount', () => {
  it('counts Awaiting user however long ago the last Event was', () => {
    state.view = 'list';
    state.sessions.clear();
    state.sessions.set(
      'a',
      session({
        id: 'a',
        isActive: false,
        status: 'awaiting_user',
        needsAttention: true,
      }),
    );
    state.sessions.set(
      'old',
      session({ id: 'old', isActive: false, errorCount: 3 }),
    );
    expect(getAttentionCount()).toBe(1);
  });

  it('does not count a parent Awaiting children', () => {
    state.view = 'list';
    state.sessions.clear();
    state.sessions.set(
      'p',
      session({ id: 'p', isActive: true, status: 'awaiting_children' }),
    );
    expect(getAttentionCount()).toBe(0);
  });
});
