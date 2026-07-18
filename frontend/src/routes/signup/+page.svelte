<script>
  import { goto } from '$app/navigation';
  import { signup } from '$lib/auth.js';

  let email = $state('');
  let password = $state('');
  let error = $state('');
  let loading = $state(false);

  async function handleSubmit(event) {
    event.preventDefault();
    loading = true;
    error = '';
    try {
      await signup(email, password);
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
      <h1 class="text-2xl font-semibold text-navy">Create your account</h1>
      <p class="text-sm text-graytext">Start drafting agreements in minutes</p>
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
        placeholder="At least 8 characters"
        minlength="8"
        required
      />
    </div>

    <button
      type="submit"
      disabled={loading}
      class="w-full px-5 py-2 bg-secondary text-white text-sm font-medium rounded-md hover:opacity-90 transition-opacity disabled:opacity-50"
    >
      {loading ? 'Creating account…' : 'Sign Up'}
    </button>

    <p class="text-center text-sm text-graytext">
      Already have an account?
      <a href="/login" class="text-primary hover:underline">Log in</a>
    </p>
  </form>
</div>
