import React, { useEffect, useMemo, useRef, useState } from 'react';
import { apiRequest } from '../api/client';
import { CoordinatorExamRequest, CoordinatorQuestionSet, NotificationItem, StudentReview, UserProfile } from '../types';

interface Props {
  user: UserProfile;
  onLogout: () => void;
  onToast?: (msg: string, type?: 'info' | 'success' | 'error') => void;
}

type Tab = 'dashboard' | 'exams' | 'question_sets';

const COORD_TABS: Tab[] = ['dashboard', 'exams', 'question_sets'];

export const CoordinatorDashboard: React.FC<Props> = ({ user, onLogout, onToast }) => {
  const [tab, setTab] = useState<Tab>(() => {
    const saved = localStorage.getItem('scmp_coord_tab') as Tab | null;
    return saved && COORD_TABS.includes(saved) ? saved : 'dashboard';
  });
  const [search, setSearch] = useState('');
  const [statusFilter, setStatusFilter] = useState<'ALL' | 'COMPLETED' | 'PENDING'>('ALL');
  const [dateFilter, setDateFilter] = useState('');
  const REVIEWS_PAGE_SIZE = 10;
  const [reviewsPage, setReviewsPage] = useState(1);

  // Live API State
  const [examRequests, setExamRequests] = useState<CoordinatorExamRequest[]>([]);
  const [reviews, setReviews] = useState<StudentReview[]>([]);
  const [assignedSets, setAssignedSets] = useState<CoordinatorQuestionSet[]>([]);
  const [qsFilter, setQsFilter] = useState<'UPCOMING' | 'COMPLETED'>('UPCOMING');
  const [notifications, setNotifications] = useState<NotificationItem[]>([]);
  const [notifOpen, setNotifOpen] = useState(false);
  const [claimingId, setClaimingId] = useState<string | null>(null);

  // Meet Link Modal State
  const [meetTarget, setMeetTarget] = useState<StudentReview | null>(null);
  const [meetInput, setMeetInput] = useState('');
  const [applyToExam, setApplyToExam] = useState(true);
  const [savingMeet, setSavingMeet] = useState(false);

  // Evaluation Modal State
  const [evalTarget, setEvalTarget] = useState<StudentReview | null>(null);
  const [theoryScore, setTheoryScore] = useState('0');
  const [practicalScore, setPracticalScore] = useState('0');
  const [practicalStartTime, setPracticalStartTime] = useState('');
  const [practicalEndTime, setPracticalEndTime] = useState('');
  const [recordingLink, setRecordingLink] = useState('');
  const [questionsAsked, setQuestionsAsked] = useState('');
  const [feedback, setFeedback] = useState('');
  const [savingEval, setSavingEval] = useState(false);
  const [refreshing, setRefreshing] = useState(false);
  const hasMountedTab = useRef(false);

  async function loadCoordinatorData() {
    try {
      const [reqRes, revRes, qsRes, notifRes] = await Promise.all([
        apiRequest<{ exam_requests: CoordinatorExamRequest[] }>('/coordinator/exam-requests'),
        apiRequest<{ reviews: StudentReview[] }>('/coordinator/reviews'),
        apiRequest<{ question_sets: CoordinatorQuestionSet[] }>('/coordinator/question-sets'),
        apiRequest<{ notifications: NotificationItem[] }>('/coordinator/notifications'),
      ]);
      setExamRequests(reqRes.exam_requests || []);
      setReviews(revRes.reviews || []);
      setAssignedSets(qsRes.question_sets || []);
      setNotifications(notifRes.notifications || []);
    } catch {
      // Non-fatal background refresh
    }
  }

  async function handleManualRefresh() {
    setRefreshing(true);
    await loadCoordinatorData();
    setRefreshing(false);
  }

  useEffect(() => {
    loadCoordinatorData();
  }, []);

  useEffect(() => {
    localStorage.setItem('scmp_coord_tab', tab);
    if (!hasMountedTab.current) {
      hasMountedTab.current = true;
      return;
    }
    loadCoordinatorData();
  }, [tab]);

  useEffect(() => {
    setReviewsPage(1);
  }, [search, statusFilter, dateFilter]);

  async function handleClaimSlot(examId: string) {
    setClaimingId(examId);
    try {
      const res = await apiRequest<{ message: string }>(`/coordinator/exam-requests/${examId}/interest`, {
        method: 'POST',
      });
      onToast?.(res.message, 'success');
      await loadCoordinatorData();
    } catch (err: any) {
      onToast?.(err.message || 'Could not claim slot.', 'error');
      await loadCoordinatorData();
    } finally {
      setClaimingId(null);
    }
  }

  async function markNotifRead(id: string) {
    try {
      await apiRequest(`/coordinator/notifications/${id}/read`, { method: 'PATCH' });
      await loadCoordinatorData();
    } catch {
      // Ignore
    }
  }

  function openMeetModal(rev: StudentReview) {
    setMeetTarget(rev);
    setMeetInput(rev.meet_link || '');
    setApplyToExam(true);
  }

  async function handleSaveMeetLink(e: React.FormEvent) {
    e.preventDefault();
    if (!meetTarget) return;
    setSavingMeet(true);
    try {
      await apiRequest(`/coordinator/reviews/${meetTarget.id}/meet-link`, {
        method: 'PATCH',
        body: JSON.stringify({ meet_link: meetInput.trim(), apply_to_exam: applyToExam }),
      });
      setMeetTarget(null);
      onToast?.('Google Meet link saved!', 'success');
      await loadCoordinatorData();
    } catch (err: any) {
      onToast?.(err.message || 'Failed to save Meet link.', 'error');
    } finally {
      setSavingMeet(false);
    }
  }

  const parsedTheory = parseInt(theoryScore, 10);
  const parsedPractical = parseInt(practicalScore, 10);
  const autoEvalResult: 'PASS' | 'FAIL' =
    !Number.isNaN(parsedTheory) &&
    !Number.isNaN(parsedPractical) &&
    parsedTheory >= 3 &&
    parsedPractical >= 3
      ? 'PASS'
      : 'FAIL';

  function openEvalModal(rev: StudentReview) {
    setEvalTarget(rev);
    setTheoryScore(rev.theory_score !== null ? String(rev.theory_score) : '0');
    setPracticalScore(rev.practical_score !== null ? String(rev.practical_score) : '0');
    setPracticalStartTime(rev.practical_start_time || '');
    setPracticalEndTime(rev.practical_end_time || '');
    setRecordingLink(rev.recording_link || '');
    setQuestionsAsked(rev.questions_asked || '');
    setFeedback(rev.feedback || '');
  }

  async function handleSaveEvaluation(e: React.FormEvent) {
    e.preventDefault();
    if (!evalTarget) return;
    if ((practicalStartTime && !practicalEndTime) || (!practicalStartTime && practicalEndTime)) {
      onToast?.('Please enter both practical start time and end time.', 'error');
      return;
    }
    if (practicalStartTime && practicalEndTime && practicalEndTime <= practicalStartTime) {
      onToast?.('Practical question end time must be greater than start time.', 'error');
      return;
    }
    setSavingEval(true);
    try {
      await apiRequest(`/coordinator/reviews/${evalTarget.id}/evaluate`, {
        method: 'PUT',
        body: JSON.stringify({
          theory_score: parseInt(theoryScore, 10) || 0,
          practical_score: parseInt(practicalScore, 10) || 0,
          practical_start_time: practicalStartTime.trim(),
          practical_end_time: practicalEndTime.trim(),
          recording_link: recordingLink.trim(),
          result: autoEvalResult,
          questions_asked: questionsAsked,
          feedback,
        }),
      });
      setEvalTarget(null);
      onToast?.('Evaluation & feedback submitted!', 'success');
      await loadCoordinatorData();
    } catch (err: any) {
      onToast?.(err.message || 'Failed to submit evaluation.', 'error');
    } finally {
      setSavingEval(false);
    }
  }

  const unreadCount = useMemo(() => notifications.filter((n) => !n.is_read).length, [notifications]);

  const stats = useMemo(() => {
    const total = reviews.length;
    const pending = reviews.filter((r) => r.status === 'PENDING').length;
    const completed = reviews.filter((r) => r.status === 'COMPLETED');
    const passed = completed.filter((r) => r.result === 'PASS').length;
    const failed = completed.filter((r) => r.result === 'FAIL').length;
    const passRate = completed.length > 0 ? Math.round((passed / completed.length) * 100) : 0;
    const failRate = completed.length > 0 ? Math.round((failed / completed.length) * 100) : 0;
    return { total, pending, completedCount: completed.length, passRate, failRate };
  }, [reviews]);

  const filteredReviews = useMemo(() => {
    const q = search.trim().toLowerCase();
    return reviews.filter((r) => {
      if (statusFilter !== 'ALL' && r.status !== statusFilter) return false;
      if (dateFilter && r.exam_date !== dateFilter) return false;
      if (q && !r.exam_name.toLowerCase().includes(q) && !r.student_name.toLowerCase().includes(q)) {
        return false;
      }
      return true;
    });
  }, [reviews, search, statusFilter, dateFilter]);

  const statusBadge = (status: 'COMPLETED' | 'PENDING') =>
    status === 'COMPLETED' ? (
      <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
        Completed
      </span>
    ) : (
      <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-amber-500/15 text-amber-300 border border-amber-500/30">
        Pending
      </span>
    );

  const resultBadge = (result: 'PENDING' | 'PASS' | 'FAIL') => {
    if (result === 'PASS') {
      return (
        <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
          Pass
        </span>
      );
    }
    if (result === 'FAIL') {
      return (
        <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-rose-500/15 text-rose-400 border border-rose-500/30">
          Failed
        </span>
      );
    }
    return (
      <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-amber-500/15 text-amber-300 border border-amber-500/30">
        Pending
      </span>
    );
  };

  const navBtn = (id: Tab, icon: string, label: string, badge?: number) => {
    const active = tab === id;
    return (
      <button
        onClick={() => setTab(id)}
        className={`w-full flex items-center justify-between gap-2 px-3.5 py-2.5 rounded-xl text-sm font-medium transition-all ${
          active
            ? 'bg-indigo-600/20 text-indigo-300 border border-indigo-500/40 shadow-sm'
            : 'text-slate-400 border border-transparent hover:bg-[#121622] hover:text-slate-200'
        }`}
      >
        <span className="flex items-center gap-3">
          <span className={`material-symbols-outlined text-lg ${active ? 'text-indigo-400' : 'text-slate-400'}`}>
            {icon}
          </span>
          <span>{label}</span>
        </span>
        {badge !== undefined && badge > 0 && (
          <span className="px-2 py-0.5 rounded-full text-[11px] font-bold bg-indigo-500/20 text-indigo-300 border border-indigo-500/30">
            {badge}
          </span>
        )}
      </button>
    );
  };

  return (
    <div className="min-h-screen flex flex-col lg:flex-row bg-[#090b10] text-slate-100">
      {/* Sidebar */}
      <aside className="w-full lg:w-64 bg-[#0a0d14] border-b lg:border-b-0 lg:border-r border-slate-800/80 p-5 flex flex-col justify-between">
        <div>
          <div className="flex items-center gap-3 pb-5 mb-5 border-b border-slate-800/70">
            <div className="w-10 h-10 rounded-lg bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-indigo-400">
              <span className="material-symbols-outlined text-2xl">hub</span>
            </div>
            <div className="min-w-0">
              <div className="text-[11px] font-semibold uppercase tracking-widest text-indigo-400">COORDINATOR</div>
              <div className="text-sm font-bold text-white truncate">{user.name}</div>
            </div>
          </div>

          <nav className="flex lg:flex-col gap-2">
            {navBtn('dashboard', 'dashboard', 'Dashboard')}
            {navBtn('exams', 'assignment', 'Exams')}
            {navBtn(
              'question_sets',
              'quiz',
              'Question Sets',
              assignedSets.filter((qs) => qs.exam_status !== 'COMPLETED').length || undefined
            )}
          </nav>
        </div>

        <div className="mt-6 pt-4 border-t border-slate-800/70">
          <button
            onClick={onLogout}
            className="w-full flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl text-sm font-medium text-rose-400 hover:bg-rose-950/30 border border-transparent hover:border-rose-500/20 transition-all"
          >
            <span className="material-symbols-outlined text-lg">logout</span>
            <span>Logout</span>
          </button>
        </div>
      </aside>

      {/* Main Content */}
      <main className="flex-1 p-5 sm:p-7 lg:p-9 max-w-7xl w-full mx-auto">
        {tab === 'dashboard' && (
          <div className="space-y-6">
            {/* Header */}
            <div className="flex items-start justify-between gap-4 flex-wrap">
              <div>
                <h1 className="font-display text-2xl font-bold text-white tracking-tight">Dashboard</h1>
                <p className="text-sm text-slate-400 mt-1">Overview of your coordinator examination activity</p>
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={handleManualRefresh}
                  disabled={refreshing}
                  className="inline-flex items-center gap-1.5 px-3.5 py-2 rounded-xl bg-[#0d1017] border border-slate-800 hover:border-indigo-500/40 disabled:opacity-50 text-xs font-semibold text-slate-200 transition-all"
                >
                  <span className={`material-symbols-outlined text-lg text-slate-400 ${refreshing ? 'animate-spin' : ''}`}>
                    refresh
                  </span>
                  <span>{refreshing ? 'Refreshing...' : 'Refresh'}</span>
                </button>
                <button
                  onClick={() => setNotifOpen(true)}
                  className="relative inline-flex items-center gap-2 px-3.5 py-2 rounded-xl bg-[#0d1017] border border-slate-800 hover:border-indigo-500/40 text-xs font-semibold text-slate-200 transition-all"
                >
                  <span className="material-symbols-outlined text-lg text-indigo-400">notifications</span>
                  <span>Notifications</span>
                  {unreadCount > 0 && (
                    <span className="px-1.5 py-0.5 rounded-full text-[10px] font-bold bg-indigo-600 text-white">
                      {unreadCount}
                    </span>
                  )}
                </button>
              </div>
            </div>

            {/* 4 Statistics Cards */}
            <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5 hover:border-indigo-500/40 transition-all">
                <div className="flex items-center justify-between mb-3">
                  <span className="text-xs font-semibold uppercase tracking-wider text-slate-400">Total Reviews</span>
                  <span className="p-2 rounded-lg bg-indigo-500/15 text-indigo-400 border border-indigo-500/30 material-symbols-outlined text-lg">
                    assignment
                  </span>
                </div>
                <div className="font-display text-3xl font-bold text-white">{String(stats.total).padStart(2, '0')}</div>
                <p className="text-xs text-slate-500 mt-1">Assigned to you</p>
              </div>

              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5 hover:border-amber-500/40 transition-all">
                <div className="flex items-center justify-between mb-3">
                  <span className="text-xs font-semibold uppercase tracking-wider text-slate-400">Pending Reviews</span>
                  <span className="p-2 rounded-lg bg-amber-500/15 text-amber-300 border border-amber-500/30 material-symbols-outlined text-lg">
                    pending_actions
                  </span>
                </div>
                <div className="font-display text-3xl font-bold text-amber-300">
                  {String(stats.pending).padStart(2, '0')}
                </div>
                <p className="text-xs text-slate-500 mt-1">Awaiting evaluation</p>
              </div>

              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5 hover:border-emerald-500/40 transition-all">
                <div className="flex items-center justify-between mb-3">
                  <span className="text-xs font-semibold uppercase tracking-wider text-slate-400">Pass Rate</span>
                  <span className="p-2 rounded-lg bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 material-symbols-outlined text-lg">
                    check_circle
                  </span>
                </div>
                <div className="font-display text-3xl font-bold text-emerald-400">{stats.passRate}%</div>
                <p className="text-xs text-slate-500 mt-1">Of completed reviews</p>
              </div>

              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5 hover:border-rose-500/40 transition-all">
                <div className="flex items-center justify-between mb-3">
                  <span className="text-xs font-semibold uppercase tracking-wider text-slate-400">Fail Rate</span>
                  <span className="p-2 rounded-lg bg-rose-500/15 text-rose-400 border border-rose-500/30 material-symbols-outlined text-lg">
                    cancel
                  </span>
                </div>
                <div className="font-display text-3xl font-bold text-rose-400">{stats.failRate}%</div>
                <p className="text-xs text-slate-500 mt-1">Of completed reviews</p>
              </div>
            </div>

            {/* Available Exam Slot Requests */}
            {(() => {
              const availableExamRequests = examRequests.filter(
                (req) =>
                  req.my_status !== 'INTERESTED' &&
                  req.my_status !== 'SELECTED' &&
                  req.status !== 'FULLY_STAFFED' &&
                  req.status !== 'SHARED' &&
                  req.filled_count < req.target_count
              );
              if (availableExamRequests.length === 0) return null;
              return (
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                <div className="mb-4">
                  <h2 className="font-display text-base font-bold text-white">Available Exam Slots</h2>
                  <p className="text-xs text-slate-400 mt-0.5">
                    First-come, first-served allocation. Slots close automatically once filled.
                  </p>
                </div>
                <div className="space-y-3">
                  {availableExamRequests.map((req) => {
                    const isAllocated = req.my_status === 'INTERESTED' || req.my_status === 'SELECTED';
                    const isClosed =
                      req.status === 'FULLY_STAFFED' ||
                      req.status === 'SHARED' ||
                      req.filled_count >= req.target_count;
                    return (
                      <div
                        key={req.id}
                        className="p-4 rounded-xl bg-[#121622] border border-slate-800/80 flex flex-wrap items-center justify-between gap-3"
                      >
                        <div>
                          <div className="font-semibold text-sm text-white">{req.sheet_name}</div>
                          <div className="text-xs text-slate-400 mt-1">
                            Slots filled: <strong>{req.filled_count} / {req.target_count}</strong>
                          </div>
                        </div>
                        <div>
                          {isAllocated ? (
                            <span className="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg bg-emerald-500/15 border border-emerald-500/30 text-emerald-300 text-xs font-semibold">
                              <span className="material-symbols-outlined text-sm">check_circle</span>
                              {req.my_slot_order > 0 ? `Slot #${req.my_slot_order} Allocated` : 'Slot Allocated'}
                            </span>
                          ) : isClosed ? (
                            <button
                              disabled
                              className="px-3.5 py-1.5 rounded-lg bg-slate-800 border border-slate-700 text-slate-400 text-xs font-semibold cursor-not-allowed"
                            >
                              Slots Filled — Closed
                            </button>
                          ) : (
                            <button
                              onClick={() => handleClaimSlot(req.id)}
                              disabled={claimingId === req.id}
                              className="px-4 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white text-xs font-semibold transition-all"
                            >
                              {claimingId === req.id ? 'Allocating...' : "I'm Interested"}
                            </button>
                          )}
                        </div>
                      </div>
                    );
                  })}
                </div>
              </div>
              );
            })()}

            {/* Recent Assigned Reviews */}
            <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
              <div className="flex items-center justify-between mb-4">
                <h2 className="font-display text-base font-bold text-white">Recent Assigned Reviews</h2>
                <button
                  onClick={() => setTab('exams')}
                  className="text-xs font-semibold text-indigo-400 hover:underline"
                >
                  View all
                </button>
              </div>

              <div className="overflow-x-auto rounded-xl border border-slate-800/80">
                <table className="w-full text-left border-collapse">
                  <thead className="bg-[#121622] text-[11px] uppercase tracking-wider text-slate-400">
                    <tr>
                      <th className="py-3 px-4">Student Name</th>
                      <th className="py-3 px-4">Exam Name</th>
                      <th className="py-3 px-4">Date</th>
                      <th className="py-3 px-4">Result</th>
                      <th className="py-3 px-4">Status</th>
                    </tr>
                  </thead>
                  <tbody>
                    {reviews.length === 0 ? (
                      <tr>
                        <td colSpan={5} className="py-8 text-center text-slate-500 text-sm">
                          No students assigned to you yet.
                        </td>
                      </tr>
                    ) : (
                      reviews.slice(0, 5).map((rev) => (
                        <tr
                          key={rev.id}
                          onClick={() => openEvalModal(rev)}
                          className="border-b border-slate-800/60 last:border-0 hover:bg-[#121622] cursor-pointer text-sm transition-colors"
                        >
                          <td className="py-3 px-4 font-medium text-white">{rev.student_name}</td>
                          <td className="py-3 px-4 text-slate-300">{rev.exam_name}</td>
                          <td className="py-3 px-4 text-slate-400 whitespace-nowrap">{rev.exam_date}</td>
                          <td className="py-3 px-4">{resultBadge(rev.result)}</td>
                          <td className="py-3 px-4">{statusBadge(rev.status)}</td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        )}

        {tab === 'exams' && (
          <div className="space-y-6">
            <div>
              <h1 className="font-display text-2xl font-bold text-white tracking-tight">Exams &amp; Student Reviews</h1>
              <p className="text-sm text-slate-400 mt-1">
                Add your Google Meet link, conduct student reviews, and submit scores &amp; feedback.
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-4 flex items-center justify-between">
                <div>
                  <div className="text-xs text-slate-400 uppercase font-semibold">Total Assigned</div>
                  <div className="font-display text-2xl font-bold text-white mt-0.5">{stats.total}</div>
                </div>
                <span className="p-2.5 rounded-xl bg-indigo-500/15 text-indigo-400 border border-indigo-500/30 material-symbols-outlined">
                  assignment
                </span>
              </div>
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-4 flex items-center justify-between">
                <div>
                  <div className="text-xs text-slate-400 uppercase font-semibold">Completed</div>
                  <div className="font-display text-2xl font-bold text-emerald-400 mt-0.5">{stats.completedCount}</div>
                </div>
                <span className="p-2.5 rounded-xl bg-emerald-500/15 text-emerald-400 border border-emerald-500/30 material-symbols-outlined">
                  task_alt
                </span>
              </div>
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-4 flex items-center justify-between">
                <div>
                  <div className="text-xs text-slate-400 uppercase font-semibold">Pending</div>
                  <div className="font-display text-2xl font-bold text-amber-300 mt-0.5">{stats.pending}</div>
                </div>
                <span className="p-2.5 rounded-xl bg-amber-500/15 text-amber-300 border border-amber-500/30 material-symbols-outlined">
                  hourglass_top
                </span>
              </div>
            </div>

            <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
              <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
                <div className="flex flex-wrap items-center gap-2">
                  {(['ALL', 'COMPLETED', 'PENDING'] as const).map((s) => (
                    <button
                      key={s}
                      onClick={() => setStatusFilter(s)}
                      className={`px-3.5 py-1.5 rounded-full text-xs font-semibold border transition-all ${
                        statusFilter === s
                          ? 'bg-indigo-600 border-indigo-500 text-white'
                          : 'bg-[#121622] border-slate-800 text-slate-400 hover:text-white'
                      }`}
                    >
                      {s === 'ALL' ? 'All' : s === 'COMPLETED' ? 'Completed' : 'Pending'}
                    </button>
                  ))}
                </div>

                <div className="flex flex-wrap items-center gap-2.5 w-full sm:w-auto">
                  <input
                    type="text"
                    placeholder="Search student or exam..."
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    className="w-full sm:w-56 px-3.5 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-slate-100 placeholder:text-slate-500 focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                  />
                  <input
                    type="date"
                    value={dateFilter}
                    onChange={(e) => setDateFilter(e.target.value)}
                    className="px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-slate-200 focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                  />
                  {(search || statusFilter !== 'ALL' || dateFilter) && (
                    <button
                      onClick={() => {
                        setSearch('');
                        setStatusFilter('ALL');
                        setDateFilter('');
                      }}
                      className="px-3 py-2 rounded-lg border border-slate-700 text-xs text-slate-300 hover:bg-slate-800"
                    >
                      Clear
                    </button>
                  )}
                </div>
              </div>

              <div className="overflow-x-auto rounded-xl border border-slate-800/80">
                <table className="w-full text-left border-collapse">
                  <thead className="bg-[#121622] text-[11px] uppercase tracking-wider text-slate-400">
                    <tr>
                      <th className="py-3 px-4">Student Name</th>
                      <th className="py-3 px-4">Exam Name</th>
                      <th className="py-3 px-4">Google Meet Link</th>
                      <th className="py-3 px-4">Scores (T / P)</th>
                      <th className="py-3 px-4">Result</th>
                      <th className="py-3 px-4">Status</th>
                      <th className="py-3 px-4 text-right">Action</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filteredReviews.length === 0 ? (
                      <tr>
                        <td colSpan={7} className="py-10 text-center text-slate-500 text-sm">
                          No assigned student reviews found.
                        </td>
                      </tr>
                    ) : (
                      filteredReviews
                        .slice((reviewsPage - 1) * REVIEWS_PAGE_SIZE, reviewsPage * REVIEWS_PAGE_SIZE)
                        .map((rev) => (
                        <tr
                          key={rev.id}
                          className="border-b border-slate-800/60 last:border-0 hover:bg-[#121622] text-sm transition-colors"
                        >
                          <td className="py-3 px-4 font-medium text-white">{rev.student_name}</td>
                          <td className="py-3 px-4 text-slate-300 text-xs">
                            <div>{rev.exam_name}</div>
                            <div className="text-slate-500">{rev.exam_date}</div>
                          </td>
                          <td className="py-3 px-4 text-xs">
                            {rev.meet_link ? (
                              <div className="flex items-center gap-2">
                                <a
                                  href={rev.meet_link}
                                  target="_blank"
                                  rel="noreferrer"
                                  className="text-indigo-400 hover:underline truncate max-w-[160px]"
                                >
                                  {rev.meet_link}
                                </a>
                                <button
                                  type="button"
                                  onClick={() => openMeetModal(rev)}
                                  className="text-slate-400 hover:text-white text-[11px] underline"
                                >
                                  Edit
                                </button>
                              </div>
                            ) : (
                              <button
                                type="button"
                                onClick={() => openMeetModal(rev)}
                                className="px-2.5 py-1 rounded-lg border border-indigo-500/40 text-indigo-300 hover:bg-indigo-600/20 text-[11px] font-semibold"
                              >
                                + Add Meet Link
                              </button>
                            )}
                          </td>
                          <td className="py-3 px-4 text-xs text-slate-300">
                            {rev.theory_score !== null && rev.practical_score !== null
                              ? `${rev.theory_score} / ${rev.practical_score}`
                              : '—'}
                          </td>
                          <td className="py-3 px-4">{resultBadge(rev.result)}</td>
                          <td className="py-3 px-4">{statusBadge(rev.status)}</td>
                          <td className="py-3 px-4 text-right whitespace-nowrap">
                            <button
                              onClick={() => openEvalModal(rev)}
                              className="px-3 py-1.5 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/30 text-indigo-300 text-xs font-semibold transition-all"
                            >
                              {rev.status === 'COMPLETED' ? 'View / Edit' : 'Evaluate'}
                            </button>
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
              {(() => {
                const totalPages = Math.max(1, Math.ceil(filteredReviews.length / REVIEWS_PAGE_SIZE));
                const safePage = Math.min(reviewsPage, totalPages);
                if (totalPages <= 1) return null;
                return (
                  <div className="flex flex-wrap items-center justify-between gap-3 pt-4 mt-4 border-t border-slate-800/80">
                    <div className="text-xs text-slate-400">
                      Showing{' '}
                      <strong className="text-white">{(safePage - 1) * REVIEWS_PAGE_SIZE + 1}</strong>–
                      <strong className="text-white">
                        {Math.min(safePage * REVIEWS_PAGE_SIZE, filteredReviews.length)}
                      </strong>{' '}
                      of <strong className="text-white">{filteredReviews.length}</strong> reviews
                    </div>
                    <div className="flex items-center gap-1.5">
                      <button
                        type="button"
                        disabled={safePage <= 1}
                        onClick={() => setReviewsPage(safePage - 1)}
                        className="px-3 py-1.5 rounded-lg bg-[#121622] border border-slate-800 hover:border-slate-700 disabled:opacity-40 text-xs font-semibold text-slate-200"
                      >
                        Previous
                      </button>
                      {Array.from({ length: totalPages }, (_, i) => i + 1).map((p) => (
                        <button
                          key={p}
                          type="button"
                          onClick={() => setReviewsPage(p)}
                          className={`w-8 h-8 rounded-lg text-xs font-semibold border transition-colors ${
                            p === safePage
                              ? 'bg-indigo-600 border-indigo-500 text-white'
                              : 'bg-[#121622] border-slate-800 text-slate-300 hover:border-slate-700'
                          }`}
                        >
                          {p}
                        </button>
                      ))}
                      <button
                        type="button"
                        disabled={safePage >= totalPages}
                        onClick={() => setReviewsPage(safePage + 1)}
                        className="px-3 py-1.5 rounded-lg bg-[#121622] border border-slate-800 hover:border-slate-700 disabled:opacity-40 text-xs font-semibold text-slate-200"
                      >
                        Next
                      </button>
                    </div>
                  </div>
                );
              })()}
            </div>
          </div>
        )}

        {tab === 'question_sets' && (() => {
          const upcomingSets = assignedSets.filter((qs) => qs.exam_status !== 'COMPLETED');
          const completedSets = assignedSets.filter((qs) => qs.exam_status === 'COMPLETED');
          const visibleSets = qsFilter === 'COMPLETED' ? completedSets : upcomingSets;
          return (
          <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h1 className="font-display text-2xl font-bold text-white tracking-tight">
                  Question Sets &amp; Exam Sheets
                </h1>
                <p className="text-sm text-slate-400 mt-1">
                  Assigned question sets and Google Sheets shared with you after Admin approval.
                </p>
              </div>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  onClick={() => setQsFilter('UPCOMING')}
                  className={`px-3.5 py-1.5 rounded-full text-xs font-semibold border transition-all ${
                    qsFilter === 'UPCOMING'
                      ? 'bg-indigo-600 border-indigo-500 text-white'
                      : 'bg-[#121622] border-slate-800 text-slate-400 hover:text-white'
                  }`}
                >
                  Upcoming ({upcomingSets.length})
                </button>
                <button
                  type="button"
                  onClick={() => setQsFilter('COMPLETED')}
                  className={`px-3.5 py-1.5 rounded-full text-xs font-semibold border transition-all ${
                    qsFilter === 'COMPLETED'
                      ? 'bg-indigo-600 border-indigo-500 text-white'
                      : 'bg-[#121622] border-slate-800 text-slate-400 hover:text-white'
                  }`}
                >
                  Completed ({completedSets.length})
                </button>
              </div>
            </div>

            {visibleSets.length === 0 ? (
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-12 text-center text-sm text-slate-500">
                {qsFilter === 'UPCOMING'
                  ? 'No upcoming question sets or exam sheets shared with you.'
                  : 'No completed exam question sets yet.'}
              </div>
            ) : (
              <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
                {visibleSets.map((qs) => (
                  <div
                    key={`${qs.exam_id}-${qs.question_set_id}`}
                    className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5 space-y-4"
                  >
                    <div className="flex flex-wrap items-start justify-between gap-3 pb-3 border-b border-slate-800/70">
                      <div>
                        <h2 className="text-sm font-bold text-white">{qs.exam_name}</h2>
                        <div className="text-xs text-slate-400 mt-0.5">{qs.exam_date}</div>
                      </div>
                      <div className="flex items-center gap-2 shrink-0">
                        <span className="px-2.5 py-1 rounded-full text-xs font-semibold bg-indigo-500/15 text-indigo-300 border border-indigo-500/30">
                          {qs.question_set_name}
                        </span>
                        {qs.spreadsheet_url && (
                          <a
                            href={qs.spreadsheet_url}
                            target="_blank"
                            rel="noopener noreferrer"
                            className="px-3 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold inline-flex items-center gap-1"
                          >
                            <span>Open Sheet</span>
                            <span className="material-symbols-outlined text-[14px]">open_in_new</span>
                          </a>
                        )}
                        <button
                          type="button"
                          title="Copy Questions"
                          onClick={() => {
                            const text =
                              `${qs.question_set_name} (${qs.exam_name})\n` +
                              qs.questions.map((q, i) => `${i + 1}. ${q}`).join('\n');
                            navigator.clipboard.writeText(text);
                            onToast?.(`${qs.question_set_name} questions copied!`, 'success');
                          }}
                          className="p-1.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-400 hover:text-white hover:border-slate-700"
                        >
                          <span className="material-symbols-outlined text-[16px]">content_copy</span>
                        </button>
                      </div>
                    </div>

                    <div className="space-y-2.5">
                      {qs.questions.map((q, idx) => (
                        <div
                          key={idx}
                          className="flex items-start gap-3 p-3 rounded-xl bg-[#121622] border border-slate-800/70"
                        >
                          <span className="w-6 h-6 rounded-lg bg-indigo-500/15 border border-indigo-500/30 text-indigo-300 text-xs font-bold flex items-center justify-center shrink-0">
                            {idx + 1}
                          </span>
                          <p className="text-xs text-slate-200 leading-relaxed">{q}</p>
                        </div>
                      ))}
                    </div>
                  </div>
                ))}
              </div>
            )}
          </div>
          );
        })()}
      </main>

      {/* Google Meet Link Modal */}
      {meetTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setMeetTarget(null)}
        >
          <form
            onSubmit={handleSaveMeetLink}
            className="w-full max-w-md rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div>
              <h3 className="font-display text-lg font-bold text-white">Google Meet Link</h3>
              <p className="text-xs text-slate-400 mt-0.5">
                {meetTarget.student_name} &bull; {meetTarget.exam_name}
              </p>
            </div>
            <div>
              <label className="block text-xs text-slate-300 mb-1">Meet URL</label>
              <input
                type="url"
                required
                value={meetInput}
                onChange={(e) => setMeetInput(e.target.value)}
                placeholder="https://meet.google.com/xxx-xxxx-xxx"
                className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
              />
            </div>
            <label className="flex items-center gap-2 text-xs text-slate-300 cursor-pointer">
              <input
                type="checkbox"
                checked={applyToExam}
                onChange={(e) => setApplyToExam(e.target.checked)}
                className="rounded bg-[#121622] border-slate-700 text-indigo-600"
              />
              Apply this Meet link to all my students in this exam
            </label>
            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setMeetTarget(null)}
                className="px-4 py-2 rounded-lg border border-slate-700 text-xs font-semibold text-slate-300"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={savingMeet}
                className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-xs font-semibold text-white"
              >
                {savingMeet ? 'Saving...' : 'Save Meet Link'}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Evaluation & Feedback Modal */}
      {evalTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setEvalTarget(null)}
        >
          <form
            onSubmit={handleSaveEvaluation}
            className="w-full max-w-xl rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-start justify-between gap-3 pb-3 border-b border-slate-800">
              <div>
                <div className="text-xs font-semibold uppercase tracking-wider text-indigo-400">
                  Student Evaluation
                </div>
                <h3 className="font-display text-lg font-bold text-white mt-0.5">{evalTarget.student_name}</h3>
                <p className="text-xs text-slate-400">{evalTarget.exam_name}</p>
              </div>
              {statusBadge(evalTarget.status)}
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Theory Score</label>
                <input
                  type="number"
                  min={0}
                  required
                  value={theoryScore}
                  onChange={(e) => setTheoryScore(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Practical Score</label>
                <input
                  type="number"
                  min={0}
                  required
                  value={practicalScore}
                  onChange={(e) => setPracticalScore(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Result</label>
                <div
                  className={`w-full px-3 py-2 rounded-lg border text-sm font-semibold flex items-center justify-center gap-1.5 transition-colors ${
                    autoEvalResult === 'PASS'
                      ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-300'
                      : 'bg-rose-500/15 border-rose-500/30 text-rose-300'
                  }`}
                >
                  <span className="material-symbols-outlined text-[18px]">
                    {autoEvalResult === 'PASS' ? 'check_circle' : 'cancel'}
                  </span>
                  <span>{autoEvalResult === 'PASS' ? 'Passed' : 'Failed'}</span>
                </div>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Practical Question Start Time</label>
                <input
                  type="time"
                  value={practicalStartTime}
                  onChange={(e) => setPracticalStartTime(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Practical Question End Time</label>
                <input
                  type="time"
                  min={practicalStartTime || undefined}
                  value={practicalEndTime}
                  onChange={(e) => setPracticalEndTime(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
                />
                {practicalStartTime && practicalEndTime && practicalEndTime <= practicalStartTime && (
                  <p className="text-[11px] text-rose-400 mt-1">End time must be after start time.</p>
                )}
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Meeting Recording Link</label>
              <input
                type="url"
                value={recordingLink}
                onChange={(e) => setRecordingLink(e.target.value)}
                placeholder="https://drive.google.com/..."
                className="w-full px-3.5 py-2 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white placeholder:text-slate-500"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Questions Asked During Exam *</label>
              <textarea
                rows={3}
                required
                value={questionsAsked}
                onChange={(e) => setQuestionsAsked(e.target.value)}
                placeholder="List the theory & practical questions asked..."
                className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Performance Feedback *</label>
              <textarea
                rows={3}
                required
                value={feedback}
                onChange={(e) => setFeedback(e.target.value)}
                placeholder="Provide constructive feedback and areas for improvement..."
                className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
              />
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                onClick={() => setEvalTarget(null)}
                className="px-4 py-2 rounded-lg border border-slate-700 text-xs font-semibold text-slate-300"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={savingEval}
                className="px-4 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-xs font-semibold text-white"
              >
                {savingEval ? 'Submitting...' : 'Submit Evaluation'}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Notifications Modal */}
      {notifOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setNotifOpen(false)}
        >
          <div
            className="w-full max-w-lg rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between mb-4">
              <h3 className="font-display text-lg font-bold text-white">Notifications</h3>
              <button onClick={() => setNotifOpen(false)} className="text-slate-400 hover:text-white text-xs font-semibold">
                Close
              </button>
            </div>
            <div className="max-h-80 overflow-y-auto overflow-x-hidden space-y-2.5 pr-1">
              {notifications.length === 0 ? (
                <div className="text-sm text-slate-500 py-8 text-center">No notifications yet.</div>
              ) : (
                notifications.map((n) => {
                  const displayTitle = n.title === 'Welcome, Coordinator!' ? `Welcome, ${user.name}!` : n.title;
                  return (
                    <div
                      key={n.id}
                      className={`p-3.5 rounded-xl border flex items-start justify-between gap-3 ${
                        n.is_read ? 'bg-[#121622]/60 border-slate-800/70 opacity-75' : 'bg-[#121622] border-indigo-500/40'
                      }`}
                    >
                      <div className="min-w-0 flex-1">
                        <div className="text-xs font-bold text-white">{displayTitle}</div>
                        <div className="text-xs text-slate-300 mt-1 break-words [overflow-wrap:anywhere]">
                          {n.message}
                        </div>
                        <div className="text-[11px] text-slate-500 mt-1.5">
                          {new Date(n.created_at).toLocaleString()}
                        </div>
                      </div>
                      {!n.is_read && (
                        <button
                          onClick={() => markNotifRead(n.id)}
                          className="shrink-0 px-2.5 py-1 rounded-lg bg-indigo-600/20 text-indigo-300 text-[11px] font-semibold"
                        >
                          Mark Read
                        </button>
                      )}
                    </div>
                  );
                })
              )}
            </div>
          </div>
        </div>
      )}
    </div>
  );
};
