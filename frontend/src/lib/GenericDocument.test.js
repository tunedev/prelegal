import { render, screen } from '@testing-library/svelte';
import { describe, expect, it } from 'vitest';
import GenericDocument from './GenericDocument.svelte';

const doc = {
  id: 'mnda',
  name: 'Mutual Non-Disclosure Agreement',
  parties: [
    { key: 'party1', label: 'Party 1' },
    { key: 'party2', label: 'Party 2' },
  ],
  fields: [
    { key: 'effectiveDate', label: 'Effective Date', kind: 'date' },
    { key: 'governingLaw', label: 'Governing Law', kind: 'text' },
  ],
  termsHtml: '<p>Standard terms body</p>',
};

describe('GenericDocument', () => {
  it('renders the document title and the standard-terms HTML', () => {
    render(GenericDocument, { props: { doc, values: { parties: {}, fields: {} } } });
    expect(screen.getByRole('heading', { name: /mutual non-disclosure agreement/i })).toBeInTheDocument();
    expect(screen.getByText('Standard terms body')).toBeInTheDocument();
  });

  it('shows filled values and formats dates', () => {
    const values = {
      parties: { party1: { name: 'Alice', title: 'Chief Executive Officer', company: 'Acme', address: '1 Main St' } },
      fields: { effectiveDate: '2026-01-15', governingLaw: 'Delaware' },
    };
    render(GenericDocument, { props: { doc, values } });

    // Company appears in both the cover page and the signature table.
    expect(screen.getAllByText('Acme').length).toBeGreaterThan(0);
    expect(screen.getByText(/January 15, 2026/)).toBeInTheDocument();
    expect(screen.getByText('Delaware')).toBeInTheDocument();
  });

  it('shows placeholders for fields the user has not provided', () => {
    render(GenericDocument, { props: { doc, values: { parties: {}, fields: {} } } });
    expect(screen.getByText(/\[Governing Law not specified\]/)).toBeInTheDocument();
  });
});
