<script>
  import '../app.css';
  import { goto } from '$app/navigation';
  import { page } from '$app/state';
  import { getCurrentUser, logout, isPublicRoute, shouldRedirectToLogin } from '$lib/auth.js';

  let { children } = $props();

  let user = $state(undefined); // undefined = checking, null = anonymous, {email} = signed in
  let checked = $state(false);

  $effect(() => {
    const path = page.url.pathname;
    (async () => {
      user = await getCurrentUser();
      checked = true;
      if (shouldRedirectToLogin(path, user)) {
        goto('/login');
      }
    })();
  });

  async function handleLogout() {
    await logout();
    user = null;
    goto('/login');
  }

  let showChrome = $derived(checked && user && !isPublicRoute(page.url.pathname));
</script>

<div class="flex flex-col h-screen bg-gray-50">
  {#if showChrome}
    <nav class="flex items-center justify-between px-6 py-3 bg-white border-b shadow-sm shrink-0">
      <div class="flex items-center gap-6">
        <a href="/" class="text-lg font-semibold text-navy">Prelegal</a>
        <a href="/" class="text-sm text-graytext hover:text-navy transition-colors">New document</a>
        <a href="/history" class="text-sm text-graytext hover:text-navy transition-colors">My documents</a>
      </div>
      <div class="flex items-center gap-4">
        <span class="text-xs text-graytext">{user.email}</span>
        <button onclick={handleLogout} class="text-xs text-graytext hover:text-navy transition-colors">
          Log out
        </button>
      </div>
    </nav>
  {/if}

  <div class="flex-1 min-h-0">
    {#if checked || isPublicRoute(page.url.pathname)}
      {@render children()}
    {/if}
  </div>
</div>
