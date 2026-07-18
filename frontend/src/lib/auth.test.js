import { afterEach, describe, expect, it, vi } from 'vitest';
import { getCurrentUser, isPublicRoute, login, logout, shouldRedirectToLogin, signup } from './auth.js';

afterEach(() => {
  vi.restoreAllMocks();
});

describe('route helpers', () => {
  it('treats /login and /signup as public', () => {
    expect(isPublicRoute('/login')).toBe(true);
    expect(isPublicRoute('/signup')).toBe(true);
    expect(isPublicRoute('/')).toBe(false);
  });

  it('redirects when there is no user on a protected route', () => {
    expect(shouldRedirectToLogin('/', null)).toBe(true);
    expect(shouldRedirectToLogin('/login', null)).toBe(false);
    expect(shouldRedirectToLogin('/', { email: 'a@b.com' })).toBe(false);
  });
});

describe('getCurrentUser', () => {
  it('returns the user when /api/me is ok', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: true, json: () => Promise.resolve({ email: 'a@b.com' }) });
    expect(await getCurrentUser()).toEqual({ email: 'a@b.com' });
  });

  it('returns null when /api/me is unauthorized', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: false });
    expect(await getCurrentUser()).toBeNull();
  });
});

describe('login and signup', () => {
  it('posts credentials and resolves on success', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: true, json: () => Promise.resolve({ email: 'a@b.com' }) });

    await login('a@b.com', 'password123');

    expect(global.fetch).toHaveBeenCalledWith(
      '/api/login',
      expect.objectContaining({ method: 'POST', body: JSON.stringify({ email: 'a@b.com', password: 'password123' }) })
    );
  });

  it('throws the server error message on failure', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: false, json: () => Promise.resolve({ error: 'incorrect email or password' }) });
    await expect(login('a@b.com', 'nope')).rejects.toThrow(/incorrect email or password/);
  });

  it('signup posts to /api/signup', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: true, json: () => Promise.resolve({ email: 'a@b.com' }) });
    await signup('a@b.com', 'password123');
    expect(global.fetch).toHaveBeenCalledWith('/api/signup', expect.objectContaining({ method: 'POST' }));
  });
});

describe('logout', () => {
  it('posts to /api/logout', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: true });
    await logout();
    expect(global.fetch).toHaveBeenCalledWith('/api/logout', { method: 'POST' });
  });
});
