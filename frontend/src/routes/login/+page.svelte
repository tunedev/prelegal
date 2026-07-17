<script>
  import { goto } from '$app/navigation';
  import { login } from '$lib/auth.js';

  let email = $state('');
  let password = $state('');
  let error = $state('');
  let loading = $state(false);

  async function handleSubmit(event) {
    event.preventDefault();
    loading = true;
    error = '';
    try {
      await login(email, password);
      goto('/');
    } catch (err) {
      error = err.message;
    } finally {
      loading = false;
    }
  }
</script>

<div class="flex h-screen items-center justify-center bg-gray-50 px-4">
  <form onsubmit={handleSubmit} class="w-full max-w-sm space-y-5 rounded-xl bg-white p-8 shadow-sm border">
    <div class="space-y-1">
      <h1 class="text-2xl font-semibold text-navy">Prelegal</h1>
      <p class="text-sm text-graytext">Log in to draft your agreements</p>
    </div>

    {#if error}
      <p class="rounded-md bg-red-50 px-3 py-2 text-sm text-red-700" role="alert">{error}</p>
    {/if}

    <div>
      <label for="email" class="block text-xs font-medium text-graytext mb-1">Email</label>
      <input
        id="email"
        type="email"
        bind:value={email}
        class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary"
        placeholder="you@company.com"
        required
      />
    </div>

    <div>
      <label for="password" class="block text-xs font-medium text-graytext mb-1">Password</label>
      <input
        id="password"
        type="password"
        bind:value={password}
        class="w-full rounded-md border border-gray-300 px-3 py-2 text-sm focus:outline-none focus:ring-2 focus:ring-primary"
        placeholder="••••••••"
        required
      />
    </div>

    <button
      type="submit"
      disabled={loading}
      class="w-full px-5 py-2 bg-secondary text-white text-sm font-medium rounded-md hover:opacity-90 transition-opacity disabled:opacity-50"
    >
      {loading ? 'Logging in…' : 'Log In'}
    </button>

    <p class="text-center text-sm text-graytext">
      Don't have an account?
      <a href="/signup" class="text-primary hover:underline">Sign up</a>
    </p>
  </form>
</div>
