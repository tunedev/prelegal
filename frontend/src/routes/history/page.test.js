import { render, screen, waitFor } from '@testing-library/svelte';
import { afterEach, describe, expect, it, vi } from 'vitest';
import HistoryPage from './+page.svelte';

afterEach(() => vi.restoreAllMocks());

describe('history page', () => {
  it('shows an empty state when there are no saved documents', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: true, json: () => Promise.resolve([]) });
    render(HistoryPage);
    await waitFor(() => expect(screen.getByText(/haven't created any documents/i)).toBeInTheDocument());
  });

  it('lists saved documents with links to reopen them', async () => {
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: () =>
        Promise.resolve([
          { id: 3, documentType: 'csa', title: 'Cloud Service Agreement — Acme', updatedAt: '2026-07-17 10:00:00' },
        ]),
    });
    render(HistoryPage);

    const link = await screen.findByText('Cloud Service Agreement — Acme');
    expect(link.closest('a')).toHaveAttribute('href', '/?draft=3');
  });
});
