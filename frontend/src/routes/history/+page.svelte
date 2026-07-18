<script>
  import { onMount } from 'svelte';

  let drafts = $state(null); // null = loading

  async function load() {
    const res = await fetch('/api/drafts');
    drafts = res.ok ? await res.json() : [];
  }

  async function remove(id) {
    await fetch(`/api/drafts/${id}`, { method: 'DELETE' });
    load();
  }

  function formatDate(ts) {
    if (!ts) return '';
    const d = new Date(ts.replace(' ', 'T') + 'Z');
    if (isNaN(d)) return ts;
    return d.toLocaleString('en-US', { dateStyle: 'medium', timeStyle: 'short' });
  }

  onMount(load);
</script>

<div class="mx-auto max-w-3xl px-6 py-8">
  <h1 class="text-xl font-semibold text-navy mb-1">My documents</h1>
  <p class="text-sm text-graytext mb-6">Reopen a saved draft to keep editing or download it again.</p>

  {#if drafts === null}
    <p class="text-sm text-graytext">Loading…</p>
  {:else if drafts.length === 0}
    <div class="rounded-lg border border-dashed border-gray-300 bg-white p-10 text-center">
      <p class="text-sm text-graytext">You haven't created any documents yet.</p>
      <a href="/" class="mt-3 inline-block text-sm text-primary hover:underline">Create your first document</a>
    </div>
  {:else}
    <ul class="space-y-3">
      {#each drafts as draft (draft.id)}
        <li class="flex items-center justify-between rounded-lg border bg-white px-4 py-3 shadow-sm">
          <div class="min-w-0">
            <a href={`/?draft=${draft.id}`} class="block truncate text-sm font-medium text-navy hover:underline">
              {draft.title}
            </a>
            <p class="text-xs text-graytext">Updated {formatDate(draft.updatedAt)}</p>
          </div>
          <div class="flex items-center gap-3 shrink-0">
            <a href={`/?draft=${draft.id}`} class="text-sm text-primary hover:underline">Open</a>
            <button onclick={() => remove(draft.id)} class="text-xs text-graytext hover:text-red-600 transition-colors">
              Delete
            </button>
          </div>
        </li>
      {/each}
    </ul>
  {/if}
</div>
