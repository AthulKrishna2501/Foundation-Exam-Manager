import React, { useEffect, useState } from 'react';
import { apiRequest } from './api/client';
import { AdminDashboard } from './pages/AdminDashboard';
import { CoordinatorDashboard } from './pages/CoordinatorDashboard';
import { LoginPage } from './pages/LoginPage';
import { SignupPage } from './pages/SignupPage';
import { PendingPage, RejectedPage } from './pages/StatusPages';
import { Batch, UserProfile } from './types';

type View = 'loading' | 'signup' | 'login' | 'pending' | 'rejected' | 'coord_dash' | 'admin_dash';

export function App() {
  const [view, setView] = useState<View>('loading');
  const [user, setUser] = useState<UserProfile | null>(null);
  const [batches, setBatches] = useState<Batch[]>([]);
  const [toast, setToast] = useState<{ msg: string; type: 'info' | 'success' | 'error' } | null>(null);

  function showToast(msg: string, type: 'info' | 'success' | 'error' = 'info') {
    setToast({ msg, type });
    setTimeout(() => setToast(null), 4000);
  }

  function routeUser(u: UserProfile) {
    setUser(u);
    if (u.role === 'ADMIN') setView('admin_dash');
    else if (u.status === 'APPROVED') setView('coord_dash');
    else if (u.status === 'REJECTED') setView('rejected');
    else setView('pending');
  }

  async function bootstrap() {
    try {
      const b = await apiRequest<{ batches: Batch[] }>('/batches');
      setBatches(b.batches || []);
    } catch {
      setBatches([]);
    }

    const token = localStorage.getItem('scmp_token');
    if (token) {
      try {
        const me = await apiRequest<{ user: UserProfile }>('/auth/me');
        routeUser(me.user);
        return;
      } catch (err: any) {
        localStorage.removeItem('scmp_token');
        setUser(null);
        setView('login');
        showToast(err?.message || 'Something unexpected occurred. Please sign in again.', 'error');
        return;
      }
    }
    setView('signup');
  }

  useEffect(() => {
    bootstrap();
  }, []);

  useEffect(() => {
    function onUnauthorized(e: Event) {
      const msg = (e as CustomEvent<string>).detail || 'Something unexpected occurred. Please sign in again.';
      localStorage.removeItem('scmp_token');
      setUser(null);
      setView('login');
      showToast(msg, 'error');
    }
    window.addEventListener('scmp:unauthorized', onUnauthorized);
    return () => window.removeEventListener('scmp:unauthorized', onUnauthorized);
  }, []);

  function handleAuthSuccess(token: string, u: UserProfile) {
    localStorage.setItem('scmp_token', token);
    routeUser(u);
  }

  async function handleLogout() {
    try {
      await apiRequest('/auth/logout', { method: 'POST' });
    } catch {
      // Ignore logout network error
    }
    localStorage.removeItem('scmp_token');
    localStorage.removeItem('scmp_admin_tab');
    localStorage.removeItem('scmp_coord_tab');
    setUser(null);
    setView('login');
    showToast('Logged out.', 'info');
  }

  return (
    <>
      {toast && (
        <div
          className={`fixed bottom-5 right-5 z-50 max-w-sm px-4 py-3 rounded-xl border text-sm font-medium shadow-2xl ${
            toast.type === 'error'
              ? 'bg-rose-950/90 border-rose-500/40 text-rose-200'
              : toast.type === 'success'
                ? 'bg-emerald-950/90 border-emerald-500/40 text-emerald-200'
                : 'bg-slate-900 border-slate-700 text-slate-100'
          }`}
        >
          {toast.msg}
        </div>
      )}

      {view === 'loading' && (
        <div className="min-h-screen flex items-center justify-center text-slate-400 text-sm">Loading...</div>
      )}
      {view === 'signup' && (
        <SignupPage
          batches={batches}
          onSuccess={handleAuthSuccess}
          onGoLogin={() => setView('login')}
          onToast={showToast}
        />
      )}
      {view === 'login' && (
        <LoginPage
          onSuccess={handleAuthSuccess}
          onGoSignup={() => setView('signup')}
          onToast={showToast}
        />
      )}
      {view === 'pending' && user && (
        <PendingPage user={user} onRefresh={bootstrap} onLogout={handleLogout} />
      )}
      {view === 'rejected' && user && <RejectedPage user={user} onLogout={handleLogout} />}
      {view === 'coord_dash' && user && (
        <CoordinatorDashboard user={user} onLogout={handleLogout} onToast={showToast} />
      )}
      {view === 'admin_dash' && user && (
        <AdminDashboard user={user} onLogout={handleLogout} onToast={showToast} />
      )}
    </>
  );
}

export default App;
