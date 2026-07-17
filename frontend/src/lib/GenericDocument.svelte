<script>
  // doc: { name, parties: [{key,label}], fields: [{key,label,kind}], termsHtml }
  // values: { parties: {key:{name,title,company,address}}, fields: {key:value} }
  let { doc, values } = $props();

  function formatDate(value) {
    if (!value) return '';
    const [y, m, d] = value.split('-').map(Number);
    if (!y || !m || !d) return value;
    return new Date(y, m - 1, d).toLocaleDateString('en-US', {
      year: 'numeric',
      month: 'long',
      day: 'numeric',
    });
  }

  function fieldValue(field) {
    const raw = values?.fields?.[field.key] ?? '';
    if (!raw) return '';
    return field.kind === 'date' ? formatDate(raw) : raw;
  }

  function party(key) {
    return values?.parties?.[key] ?? {};
  }
</script>

<div class="document">
  <h1>{doc.name}</h1>

  <section class="cover-page">
    <h2>Cover Page</h2>

    {#each doc.parties as p}
      {@const info = party(p.key)}
      <div class="cover-field">
        <h3>{p.label}</h3>
        <p>
          <span class="term">Company:</span>
          {#if info.company}{info.company}{:else}<span class="blank">[{p.label} company]</span>{/if}
        </p>
        <p>
          <span class="term">Name:</span>
          {#if info.name}{info.name}{:else}<span class="blank">[Name]</span>{/if}
          {#if info.title}, {info.title}{/if}
        </p>
        <p>
          <span class="term">Notice Address:</span>
          {#if info.address}{info.address}{:else}<span class="blank">[Address]</span>{/if}
        </p>
      </div>
    {/each}

    {#each doc.fields as field}
      {@const value = fieldValue(field)}
      <div class="cover-field">
        <h3>{field.label}</h3>
        <p>
          {#if value}{value}{:else}<span class="blank">[{field.label} not specified]</span>{/if}
        </p>
      </div>
    {/each}
  </section>

  <section class="terms">
    <!-- termsHtml is our own trusted, server-rendered template markdown. -->
    {@html doc.termsHtml}
  </section>

  <section class="signatures">
    <h2>Signatures</h2>
    <table class="signature-table">
      <thead>
        <tr>
          <th></th>
          {#each doc.parties as p}<th>{p.label}</th>{/each}
        </tr>
      </thead>
      <tbody>
        {#each ['Signature', 'Print Name', 'Title', 'Company', 'Date'] as row}
          <tr>
            <td class="row-label">{row}</td>
            {#each doc.parties as p}
              {@const info = party(p.key)}
              <td>
                {#if row === 'Print Name'}{info.name ?? ''}
                {:else if row === 'Title'}{info.title ?? ''}
                {:else if row === 'Company'}{info.company ?? ''}
                {/if}
              </td>
            {/each}
          </tr>
        {/each}
      </tbody>
    </table>
  </section>

  <footer class="disclaimer">
    This document is a draft generated for convenience and does not constitute legal advice.
    Have it reviewed by a qualified attorney before signing.
  </footer>
</div>

<style>
  .document {
    font-family: 'Georgia', 'Times New Roman', serif;
    font-size: 11pt;
    line-height: 1.6;
    color: #1a1a1a;
    padding: 48px 56px;
    background: #ffffff;
    max-width: 800px;
    margin: 0 auto;
  }

  h1 {
    font-size: 18pt;
    font-weight: bold;
    text-align: center;
    margin-bottom: 24px;
  }

  h2 {
    font-size: 13pt;
    font-weight: bold;
    margin-top: 28px;
    margin-bottom: 8px;
    border-bottom: 1px solid #333;
    padding-bottom: 4px;
  }

  h3 {
    font-size: 11pt;
    font-weight: bold;
    margin-top: 16px;
    margin-bottom: 4px;
  }

  p {
    margin: 4px 0;
  }

  .term {
    font-weight: bold;
  }

  .blank {
    color: #999;
    font-style: italic;
  }

  .cover-field {
    margin-bottom: 10px;
  }

  /* Server-rendered standard terms use the template's own span markers. */
  .terms :global(.header_2) {
    font-weight: bold;
  }
  .terms :global(.coverpage_link),
  .terms :global(.orderform_link),
  .terms :global(.keyterms_link) {
    font-weight: bold;
  }
  .terms :global(table) {
    width: 100%;
    border-collapse: collapse;
    margin: 12px 0;
    font-size: 10pt;
  }
  .terms :global(th),
  .terms :global(td) {
    border: 1px solid #333;
    padding: 6px 8px;
    vertical-align: top;
  }

  .signature-table {
    width: 100%;
    border-collapse: collapse;
    margin: 12px 0 20px;
    font-size: 10pt;
  }

  .signature-table th,
  .signature-table td {
    border: 1px solid #333;
    padding: 8px 10px;
    vertical-align: top;
    height: 28px;
  }

  .signature-table th {
    background-color: #f0f0f0;
    font-weight: bold;
    text-align: center;
  }

  .signature-table .row-label {
    font-weight: bold;
    background-color: #f9f9f9;
  }

  .disclaimer {
    margin-top: 28px;
    padding-top: 12px;
    border-top: 1px solid #ccc;
    font-size: 8pt;
    font-style: italic;
    color: #666;
  }
</style>
