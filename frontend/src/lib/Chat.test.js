import { render, screen, fireEvent, waitFor } from '@testing-library/svelte';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Chat from './Chat.svelte';

function fakeStream(chunks) {
  const encoder = new TextEncoder();
  let i = 0;
  return new ReadableStream({
    pull(controller) {
      if (i < chunks.length) {
        controller.enqueue(encoder.encode(chunks[i++]));
      } else {
        controller.close();
      }
    },
  });
}

// A stream whose chunks are pushed externally, so a test can assert on
// intermediate UI state between chunks arriving.
function controlledStream() {
  const encoder = new TextEncoder();
  let controllerRef;
  const stream = new ReadableStream({
    start(controller) {
      controllerRef = controller;
    },
  });
  return {
    stream,
    push: (chunk) => controllerRef.enqueue(encoder.encode(chunk)),
    close: () => controllerRef.close(),
  };
}

// renderChat renders Chat with sensible default props, letting each test
// override just what it cares about.
function renderChat(props = {}) {
  return render(Chat, {
    props: { documentType: '', onDocumentType: vi.fn(), onFormData: vi.fn(), ...props },
  });
}

const sampleFormData = {
  parties: { party1: { name: 'Alice', title: '', company: '', address: '' } },
  fields: { purpose: '', governingLaw: '' },
};

beforeEach(() => {
  vi.restoreAllMocks();
});

describe('Chat', () => {
  it('shows an initial, document-agnostic greeting message', () => {
    renderChat();
    expect(screen.getByText(/what kind of document do you need/i)).toBeInTheDocument();
  });

  it('sends the conversation and chosen documentType to /api/chat', async () => {
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      body: fakeStream([`event: message\ndata: ${JSON.stringify('Hi there')}\n\n`]),
    });

    renderChat({ documentType: 'mnda' });

    const input = screen.getByPlaceholderText(/type your message/i);
    await fireEvent.input(input, { target: { value: "I'm Alice" } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    expect(global.fetch).toHaveBeenCalledWith(
      '/api/chat',
      expect.objectContaining({
        method: 'POST',
        body: expect.stringContaining('"documentType":"mnda"'),
      })
    );

    await waitFor(() => {
      expect(screen.getByText('Hi there')).toBeInTheDocument();
    });
  });

  it('reports the classified document when the backend sends a documentType event', async () => {
    const onDocumentType = vi.fn();
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      body: fakeStream([
        `event: message\ndata: ${JSON.stringify('Sure, a cloud service agreement.')}\n\n`,
        `event: documentType\ndata: ${JSON.stringify({ documentType: 'csa' })}\n\n`,
      ]),
    });

    renderChat({ onDocumentType });

    await fireEvent.input(screen.getByPlaceholderText(/type your message/i), { target: { value: 'I need a CSA' } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    await waitFor(() => {
      expect(onDocumentType).toHaveBeenCalledWith('csa');
    });
  });

  it('ignores an empty documentType event (nothing chosen yet)', async () => {
    const onDocumentType = vi.fn();
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      body: fakeStream([`event: documentType\ndata: ${JSON.stringify({ documentType: '' })}\n\n`]),
    });

    renderChat({ onDocumentType });

    await fireEvent.input(screen.getByPlaceholderText(/type your message/i), { target: { value: 'hmm' } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    await waitFor(() => expect(global.fetch).toHaveBeenCalled());
    expect(onDocumentType).not.toHaveBeenCalled();
  });

  it('reports extracted form data once a document is chosen', async () => {
    const onFormData = vi.fn();
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      body: fakeStream([
        `event: message\ndata: ${JSON.stringify('Got it.')}\n\n`,
        `event: formData\ndata: ${JSON.stringify(sampleFormData)}\n\n`,
      ]),
    });

    renderChat({ documentType: 'mnda', onFormData });

    await fireEvent.input(screen.getByPlaceholderText(/type your message/i), { target: { value: "I'm Alice" } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    await waitFor(() => {
      expect(onFormData).toHaveBeenCalledWith(sampleFormData);
    });
  });

  it('shows an error message and re-enables input when the backend sends an error event', async () => {
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      body: fakeStream([`event: error\ndata: ${JSON.stringify('upstream failed')}\n\n`]),
    });

    renderChat();

    await fireEvent.input(screen.getByPlaceholderText(/type your message/i), { target: { value: 'hi' } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    await waitFor(() => {
      expect(screen.getByText(/something went wrong/i)).toBeInTheDocument();
    });
    expect(screen.getByRole('button', { name: /send/i })).not.toBeDisabled();
  });

  it('shows an error message when the network request itself fails', async () => {
    global.fetch = vi.fn().mockRejectedValue(new Error('network down'));

    renderChat();

    await fireEvent.input(screen.getByPlaceholderText(/type your message/i), { target: { value: 'hi' } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    await waitFor(() => {
      expect(screen.getByText(/something went wrong/i)).toBeInTheDocument();
    });
    expect(screen.getByRole('button', { name: /send/i })).not.toBeDisabled();
  });

  it('shows an error message when the response status is not ok', async () => {
    global.fetch = vi.fn().mockResolvedValue({ ok: false, status: 500 });

    renderChat();

    await fireEvent.input(screen.getByPlaceholderText(/type your message/i), { target: { value: 'hi' } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    await waitFor(() => {
      expect(screen.getByText(/something went wrong/i)).toBeInTheDocument();
    });
  });

  it('shows a thinking indicator before the first reply chunk arrives', async () => {
    const { stream, push, close } = controlledStream();
    global.fetch = vi.fn().mockResolvedValue({ ok: true, body: stream });

    renderChat();

    await fireEvent.input(screen.getByPlaceholderText(/type your message/i), { target: { value: 'hi' } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    await waitFor(() => {
      expect(screen.getByLabelText(/thinking/i)).toBeInTheDocument();
    });

    push(`event: message\ndata: ${JSON.stringify('Hello!')}\n\n`);
    await waitFor(() => {
      expect(screen.getByText('Hello!')).toBeInTheDocument();
      expect(screen.queryByLabelText(/thinking/i)).not.toBeInTheDocument();
    });

    close();
  });

  it('shows an "updating document" indicator between the reply finishing and form data arriving', async () => {
    const { stream, push, close } = controlledStream();
    const onFormData = vi.fn();
    global.fetch = vi.fn().mockResolvedValue({ ok: true, body: stream });

    renderChat({ documentType: 'mnda', onFormData });

    await fireEvent.input(screen.getByPlaceholderText(/type your message/i), { target: { value: 'hi' } });
    await fireEvent.click(screen.getByRole('button', { name: /send/i }));

    push(`event: message\ndata: ${JSON.stringify('Hello!')}\n\n`);
    await waitFor(() => expect(screen.getByText('Hello!')).toBeInTheDocument());

    expect(screen.queryByText(/updating document/i)).not.toBeInTheDocument();

    push('event: replyDone\ndata: {}\n\n');
    await waitFor(() => {
      expect(screen.getByText(/updating document/i)).toBeInTheDocument();
    });

    push(`event: formData\ndata: ${JSON.stringify(sampleFormData)}\n\n`);
    close();
    await waitFor(() => {
      expect(onFormData).toHaveBeenCalledWith(sampleFormData);
      expect(screen.queryByText(/updating document/i)).not.toBeInTheDocument();
    });
  });
});
