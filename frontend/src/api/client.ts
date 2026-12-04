const API_BASE = import.meta.env.VITE_API_BASE || 'http://localhost:8080/api';

export async function apiRequest<T>(path: string, options: RequestInit = {}): Promise<T> {
  const token = localStorage.getItem('scmp_token');
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
    ...(options.headers as Record<string, string> | undefined),
  };
  if (token) {
    headers['Authorization'] = `Bearer ${token}`;
  }

  const res = await fetch(`${API_BASE}${path}`, { ...options, headers });
  const data = await res.json().catch(() => ({}));
  if (!res.ok) {
    const errMsg = data.error || `Request failed (${res.status})`;
    if (res.status === 401 && token && !path.startsWith('/auth/login') && !path.startsWith('/auth/signup')) {
      window.dispatchEvent(new CustomEvent('scmp:unauthorized', { detail: errMsg }));
    }
    throw new Error(errMsg);
  }
  return data as T;
}
