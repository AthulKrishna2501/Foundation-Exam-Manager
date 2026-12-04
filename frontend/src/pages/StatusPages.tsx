import React from 'react';
import { StatusBadge } from '../components/StatusBadge';
import { UserProfile } from '../types';

export const PendingPage: React.FC<{ user: UserProfile; onRefresh: () => void; onLogout: () => void }> = ({
  user,
  onRefresh,
  onLogout,
}) => (
  <main className="min-h-screen flex items-center justify-center p-4 bg-[#090b10]">
    <div className="w-full max-w-lg rounded-2xl border border-amber-500/30 bg-[#0d1017] p-8 text-center shadow-2xl">
      <div className="w-14 h-14 mx-auto mb-4 rounded-2xl bg-amber-500/15 border border-amber-500/30 flex items-center justify-center text-amber-300">
        <span className="material-symbols-outlined text-3xl">hourglass_top</span>
      </div>
      <div className="mb-3">
        <StatusBadge status="PENDING" />
      </div>
      <h1 className="font-display text-2xl font-bold text-white mb-2">Waiting for Admin Approval</h1>
      <p className="text-sm text-slate-400 leading-relaxed mb-6">
        Your coordinator registration has been submitted successfully. Your request is currently waiting for admin
        approval. You will be able to access the dashboard once your request is approved.
      </p>
      <div className="rounded-xl bg-[#121622] border border-slate-800 p-4 text-left text-xs text-slate-300 space-y-1.5 mb-6">
        <div>
          <span className="text-slate-500">Name:</span> <strong>{user.name}</strong>
        </div>
        <div>
          <span className="text-slate-500">Email:</span> {user.email}
        </div>
        <div>
          <span className="text-slate-500">Batch:</span> {user.batch_name || '—'}
        </div>
      </div>
      <div className="flex justify-center gap-3">
        <button
          onClick={onRefresh}
          className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-xs font-semibold text-white"
        >
          Check Status
        </button>
        <button
          onClick={onLogout}
          className="px-4 py-2 rounded-lg border border-slate-700 hover:bg-slate-800 text-xs font-semibold text-slate-300"
        >
          Sign Out
        </button>
      </div>
    </div>
  </main>
);

export const RejectedPage: React.FC<{ user: UserProfile; onLogout: () => void }> = ({ user, onLogout }) => (
  <main className="min-h-screen flex items-center justify-center p-4 bg-[#090b10]">
    <div className="w-full max-w-lg rounded-2xl border border-rose-500/30 bg-[#0d1017] p-8 text-center shadow-2xl">
      <div className="w-14 h-14 mx-auto mb-4 rounded-2xl bg-rose-500/15 border border-rose-500/30 flex items-center justify-center text-rose-400">
        <span className="material-symbols-outlined text-3xl">cancel</span>
      </div>
      <div className="mb-3">
        <StatusBadge status="REJECTED" />
      </div>
      <h1 className="font-display text-2xl font-bold text-white mb-2">Application Not Approved</h1>
      <p className="text-sm text-slate-400 mb-5">
        Your coordinator application was reviewed and rejected by the Admin.
      </p>
      <div className="rounded-xl bg-rose-950/30 border border-rose-500/30 p-4 text-left mb-6">
        <div className="text-xs font-semibold uppercase tracking-wider text-rose-300 mb-1">Rejection Reason</div>
        <div className="text-sm text-rose-100">{user.rejection_reason || 'No reason provided.'}</div>
      </div>
      <button
        onClick={onLogout}
        className="px-5 py-2 rounded-lg border border-slate-700 hover:bg-slate-800 text-xs font-semibold text-slate-300"
      >
        Sign Out
      </button>
    </div>
  </main>
);
