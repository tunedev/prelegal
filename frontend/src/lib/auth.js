const PUBLIC_ROUTES = ['/login', '/signup'];

export function isPublicRoute(pathname) {
  return PUBLIC_ROUTES.includes(pathname);
}

export function shouldRedirectToLogin(pathname, user) {
  return !isPublicRoute(pathname) && !user;
}

// getCurrentUser returns the authenticated user ({ email }) or null.
export async function getCurrentUser() {
  const res = await fetch('/api/me');
  if (!res.ok) return null;
  return res.json();
}

export async function signup(email, password) {
  return postCredentials('/api/signup', email, password);
}

export async function login(email, password) {
  return postCredentials('/api/login', email, password);
}

export async function logout() {
  await fetch('/api/logout', { method: 'POST' });
}

async function postCredentials(url, email, password) {
  const res = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ email, password }),
  });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new Error(data.error || 'Something went wrong. Please try again.');
  }
  return data;
}
