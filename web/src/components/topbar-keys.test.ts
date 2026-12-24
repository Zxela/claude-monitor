import { describe, it, expect, vi, beforeAll, beforeEach } from 'vitest';

vi.mock('../api', () => ({ fetchStats: () => new Promise(() => {}) }));

import { render } from './topbar';

const slash = (init: KeyboardEventInit = {}) => {
  const e = new KeyboardEvent('keydown', {
    ...init,
    key: '/',
    bubbles: true,
    cancelable: true,
  });
  document.body.dispatchEvent(e);
  return e;
};

describe('search shortcut', () => {
  let input: HTMLInputElement;

  beforeAll(() => {
    const mount = document.createElement('div');
    document.body.appendChild(mount);
    render(mount);
    input = mount.querySelector<HTMLInputElement>('.search-box input')!;
  });

  beforeEach(() => input.blur());

  it.each(['metaKey', 'ctrlKey', 'altKey'])(
    'leaves / to the browser while %s is held',
    (mod) => {
      expect(slash({ [mod]: true }).defaultPrevented).toBe(false);
      expect(document.activeElement).not.toBe(input);
    },
  );

  it.each([{}, { shiftKey: true }])('focuses search on / with %o', (init) => {
    expect(slash(init).defaultPrevented).toBe(true);
    expect(document.activeElement).toBe(input);
  });
});
