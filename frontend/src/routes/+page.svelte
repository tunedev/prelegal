<script>
  import GenericDocument from '$lib/GenericDocument.svelte';
  import Chat from '$lib/Chat.svelte';
  import { generatePdf } from '$lib/generatePdf.js';
  import { page } from '$app/state';

  let selectedDocId = $state('');
  let doc = $state(null); // { id, name, parties, fields, termsHtml }
  let values = $state({ parties: {}, fields: {} });
  let draftId = $state(null);
  let saved = $state(false);

  // sessionKey remounts the chat when starting a new document or reopening a
  // saved one, so its conversation resets; it stays stable while the chat is
  // mid-flow selecting/gathering a document.
  let sessionKey = $state('new');
  let loadedParam = $state(null);

  async function loadSpec(id) {
    const res = await fetch(`/api/documents/${id}`);
    return res.ok ? res.json() : null;
  }

  async function selectDocument(id) {
    if (id === selectedDocId) return;
    const spec = await loadSpec(id);
    if (!spec) return;
    doc = spec;
    selectedDocId = id;
    values = { parties: {}, fields: {} };
    draftId = null;
    saved = false;
  }

  function hasContent(v) {
    const parties = Object.values(v.parties || {});
    const fields = Object.values(v.fields || {});
    const filled = (x) => x && String(x).trim() !== '';
    return parties.some((p) => Object.values(p).some(filled)) || fields.some(filled);
  }

  let saving = false;
  let pending = false;

  async function autosave() {
    if (!doc || !hasContent(values)) return;
    if (saving) {
      pending = true;
      return;
    }
    saving = true;
    try {
      if (draftId == null) {
        const res = await fetch('/api/drafts', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ documentType: selectedDocId, values }),
        });
        if (res.ok) draftId = (await res.json()).id;
      } else {
        await fetch(`/api/drafts/${draftId}`, {
          method: 'PUT',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ documentType: selectedDocId, values }),
        });
      }
      saved = true;
    } finally {
      saving = false;
      if (pending) {
        pending = false;
        autosave();
      }
    }
  }

  function onFormData(data) {
    values = data;
    saved = false;
    autosave();
  }

  async function reopenDraft(id) {
    const res = await fetch(`/api/drafts/${id}`);
    if (!res.ok) return;
    const draft = await res.json();
    const spec = await loadSpec(draft.documentType);
    if (!spec) return;
    doc = spec;
    selectedDocId = draft.documentType;
    values = draft.values;
    draftId = draft.id;
    saved = true;
    sessionKey = `draft-${id}`;
  }

  function startNew() {
    selectedDocId = '';
    doc = null;
    values = { parties: {}, fields: {} };
    draftId = null;
    saved = false;
    sessionKey = `new-${Date.now()}`;
  }

  $effect(() => {
    const param = page.url.searchParams.get('draft');
    if (param && param !== loadedParam) {
      loadedParam = param;
      reopenDraft(param);
    } else if (!param && loadedParam) {
      loadedParam = null;
      startNew();
    }
  });
</script>

<div class="app-root flex flex-col h-full bg-gray-50">
  <header class="app-header flex items-center justify-between px-6 py-3 bg-white border-b shrink-0">
    <div>
      <h2 class="text-base font-semibold text-navy">{doc ? doc.name : 'New document'}</h2>
      <p class="text-xs text-graytext">
        {doc ? (saved ? 'All changes saved' : 'Saving…') : 'Chat with the assistant to choose a document'}
      </p>
    </div>
    <button
      onclick={generatePdf}
      disabled={!doc}
      class="px-5 py-2 bg-gray-900 text-white text-sm font-medium rounded-md hover:bg-gray-700 transition-colors disabled:opacity-40"
    >
      Save as PDF
    </button>
  </header>

  <div class="flex flex-1 min-h-0">
    <div class="chat-panel w-2/5 min-h-0 overflow-hidden border-r bg-white">
      {#key sessionKey}
        <Chat
          documentType={selectedDocId}
          onDocumentType={(id) => selectDocument(id)}
          onFormData={onFormData}
        />
      {/key}
    </div>

    <div class="preview-panel flex-1 overflow-y-auto bg-gray-100 p-6">
      {#if doc}
        <div class="disclaimer-banner mb-4 rounded-md bg-yellow-50 border border-yellow-200 px-4 py-2 text-xs text-yellow-800">
          Draft only — this is not legal advice. Have this document reviewed by a qualified attorney before signing.
        </div>
        <div id="document-preview" class="shadow-md">
          <GenericDocument {doc} {values} />
        </div>
      {:else}
        <div class="flex h-full items-center justify-center text-center text-gray-400">
          <p class="max-w-sm text-sm">
            Your document preview will appear here once you tell the assistant which document you'd like to create.
          </p>
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  @media print {
    :global(nav),
    .app-header,
    :global(.chat-panel),
    .disclaimer-banner {
      display: none !important;
    }

    :global(.app-root),
    :global(.app-root > div) {
      display: block !important;
      height: auto !important;
      overflow: visible !important;
      background: white !important;
    }

    :global(#document-preview) {
      box-shadow: none !important;
      max-width: 100% !important;
    }

    :global(.preview-panel) {
      overflow: visible !important;
      background: white !important;
      padding: 0 !important;
    }
  }
</style>
