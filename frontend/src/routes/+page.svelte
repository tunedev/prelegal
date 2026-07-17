<script>
  import GenericDocument from '$lib/GenericDocument.svelte';
  import Chat from '$lib/Chat.svelte';
  import { generatePdf } from '$lib/generatePdf.js';

  let selectedDocId = $state('');
  let doc = $state(null); // { id, name, parties, fields, termsHtml }
  let values = $state({ parties: {}, fields: {} });

  async function selectDocument(id) {
    if (id === selectedDocId) return;
    const res = await fetch(`/api/documents/${id}`);
    if (!res.ok) return;
    doc = await res.json();
    selectedDocId = id;
    values = { parties: {}, fields: {} };
  }

  function handleDownload() {
    generatePdf();
  }
</script>

<div class="app-root flex flex-col h-full bg-gray-50">
  <header class="app-header flex items-center justify-between px-6 py-4 bg-white border-b shadow-sm shrink-0">
    <div>
      <h1 class="text-xl font-semibold text-gray-900">{doc ? doc.name : 'Legal Document Creator'}</h1>
      <p class="text-sm text-gray-500">
        {doc
          ? 'Chat with the assistant to fill in the details, then download your document as a PDF'
          : 'Tell the assistant what kind of document you need to get started'}
      </p>
    </div>
    <button
      onclick={handleDownload}
      disabled={!doc}
      class="px-5 py-2 bg-gray-900 text-white text-sm font-medium rounded-md hover:bg-gray-700 transition-colors disabled:opacity-40"
    >
      Save as PDF
    </button>
  </header>

  <div class="flex flex-1 min-h-0">
    <!-- Chat Panel -->
    <div class="chat-panel w-2/5 min-h-0 overflow-hidden border-r bg-white">
      <Chat
        documentType={selectedDocId}
        onDocumentType={(id) => selectDocument(id)}
        onFormData={(data) => (values = data)}
      />
    </div>

    <!-- Preview Panel -->
    <div class="preview-panel flex-1 overflow-y-auto bg-gray-100 p-6">
      {#if doc}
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
    :global(.app-header),
    :global(.chat-panel) {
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
