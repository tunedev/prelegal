import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { createRawSnippet } from 'svelte';
import { goto } from '$app/navigation';
import { page } from '$app/state';
import Layout from './+layout.svelte';

function setPath(path) {
  page.url = new URL(`http://localhost${path}`);
}

// mockAuth makes /api/me return the given user (or 401 when null) and any
// other request succeed.
function mockAuth(user) {
  global.fetch = vi.fn((url) => {
    if (url === '/api/me') {
      return Promise.resolve(user ? { ok: true, json: () => Promise.resolve(user) } : { ok: false });
    }
    return Promise.resolve({ ok: true, json: () => Promise.resolve({}) });
  });
}

const childrenSnippet = createRawSnippet(() => ({
  render: () => '<div data-testid="child">child content</div>',
}));

describe('root layout auth guard', () => {
  beforeEach(() => {
    goto.mockClear();
    vi.restoreAllMocks();
    setPath('/');
  });

  it('redirects to /login when not authenticated on a protected route', async () => {
    mockAuth(null);
    render(Layout, { props: { children: childrenSnippet } });
    await waitFor(() => expect(goto).toHaveBeenCalledWith('/login'));
  });

  it('does not redirect when authenticated', async () => {
    mockAuth({ email: 'a@b.com' });
    render(Layout, { props: { children: childrenSnippet } });
    await waitFor(() => expect(screen.getByText('a@b.com')).toBeInTheDocument());
    expect(goto).not.toHaveBeenCalled();
  });

  it('does not redirect while already on /login', async () => {
    setPath('/login');
    mockAuth(null);
    render(Layout, { props: { children: childrenSnippet } });
    await waitFor(() => expect(global.fetch).toHaveBeenCalled());
    expect(goto).not.toHaveBeenCalled();
  });

  it('shows nav with a logout button when authenticated, and logs out on click', async () => {
    mockAuth({ email: 'a@b.com' });
    render(Layout, { props: { children: childrenSnippet } });

    const logoutBtn = await screen.findByRole('button', { name: /log out/i });
    await fireEvent.click(logoutBtn);

    await waitFor(() => expect(goto).toHaveBeenCalledWith('/login'));
    expect(global.fetch).toHaveBeenCalledWith('/api/logout', { method: 'POST' });
  });

  it('does not show nav on /login', async () => {
    setPath('/login');
    mockAuth(null);
    render(Layout, { props: { children: childrenSnippet } });
    await waitFor(() => expect(global.fetch).toHaveBeenCalled());
    expect(screen.queryByRole('button', { name: /log out/i })).not.toBeInTheDocument();
  });
});
