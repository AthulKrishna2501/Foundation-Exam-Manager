import React, { useState } from 'react';
import { apiRequest } from '../api/client';
import { UserProfile } from '../types';

interface Props {
  onSuccess: (token: string, user: UserProfile) => void;
  onGoSignup: () => void;
  onToast: (msg: string, type?: 'info' | 'success' | 'error') => void;
}

export const LoginPage: React.FC<Props> = ({ onSuccess, onGoSignup, onToast }) => {
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [showPass, setShowPass] = useState(false);
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    try {
      const res = await apiRequest<{ token: string; user: UserProfile }>('/auth/login', {
        method: 'POST',
        body: JSON.stringify({ email, password }),
      });
      onSuccess(res.token, res.user);
    } catch (err: any) {
      onToast(err.message || 'Sign in failed.', 'error');
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="min-h-screen flex items-center justify-center p-4 bg-[#090b10]">
      <div className="w-full max-w-md rounded-2xl border border-slate-800 bg-[#0d1017] p-7 shadow-2xl">
        <div className="flex items-center gap-3 mb-6">
          <div className="w-10 h-10 rounded-lg bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-indigo-400">
            <span className="material-symbols-outlined">hub</span>
          </div>
          <div>
            <div className="text-xs font-semibold uppercase tracking-widest text-indigo-400">PORTAL SIGN IN</div>
            <h1 className="font-display text-xl font-bold text-white">Welcome Back</h1>
          </div>
        </div>

        <form className="space-y-4" onSubmit={handleSubmit}>
          <div>
            <label className="block text-slate-300 text-xs font-medium mb-1">Email Address</label>
            <input
              type="email"
              required
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@gmail.com"
              className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-sm focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
            />
          </div>
          <div>
            <label className="block text-slate-300 text-xs font-medium mb-1">Password</label>
            <div className="relative">
              <input
                type={showPass ? 'text' : 'password'}
                required
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                placeholder="••••••••"
                className="w-full px-3.5 pr-10 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-sm focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
              />
              <button
                type="button"
                onClick={() => setShowPass(!showPass)}
                className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-200"
              >
                <span className="material-symbols-outlined text-lg">
                  {showPass ? 'visibility_off' : 'visibility'}
                </span>
              </button>
            </div>
          </div>
          <button
            type="submit"
            disabled={loading}
            className="w-full py-2.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white text-sm font-semibold shadow-lg shadow-indigo-600/25"
          >
            {loading ? 'Signing in...' : 'Sign In'}
          </button>
        </form>

        <div className="mt-5 pt-4 border-t border-slate-800/60 flex items-center justify-between text-xs text-slate-400">
          <span>Need an account?</span>
          <button onClick={onGoSignup} className="font-semibold text-indigo-400 hover:underline">
            Register Here
          </button>
        </div>
      </div>
    </main>
  );
};
