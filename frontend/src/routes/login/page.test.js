import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import { goto } from '$app/navigation';
import LoginPage from './+page.svelte';

describe('login page', () => {
  beforeEach(() => {
    goto.mockClear();
    vi.restoreAllMocks();
  });

  it('renders email and password fields and a submit button', () => {
    render(LoginPage);
    expect(screen.getByLabelText(/email/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/password/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /log in/i })).toBeInTheDocument();
  });

  it('logs in and navigates to / on success', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: true, json: () => Promise.resolve({ email: 'a@b.com' }) });
    render(LoginPage);

    await fireEvent.input(screen.getByLabelText(/email/i), { target: { value: 'a@b.com' } });
    await fireEvent.input(screen.getByLabelText(/password/i), { target: { value: 'password123' } });
    await fireEvent.click(screen.getByRole('button', { name: /log in/i }));

    await waitFor(() => expect(goto).toHaveBeenCalledWith('/'));
  });

  it('shows an error and does not navigate when credentials are rejected', async () => {
    global.fetch = vi.fn().mockResolvedValue({
      ok: false,
      json: () => Promise.resolve({ error: 'incorrect email or password' }),
    });
    render(LoginPage);

    await fireEvent.input(screen.getByLabelText(/email/i), { target: { value: 'a@b.com' } });
    await fireEvent.input(screen.getByLabelText(/password/i), { target: { value: 'wrong' } });
    await fireEvent.click(screen.getByRole('button', { name: /log in/i }));

    await waitFor(() => expect(screen.getByRole('alert')).toHaveTextContent(/incorrect email or password/i));
    expect(goto).not.toHaveBeenCalled();
  });
});
