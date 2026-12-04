import React, { useEffect, useMemo, useRef, useState } from 'react';
import { apiRequest } from '../api/client';
import { StatusBadge } from '../components/StatusBadge';
import { AdminOverview, Batch, CoordinatorSummary, Exam, ExamCoordinator, LiveExamProgress, QuestionSet, StudentReview, UserProfile } from '../types';

interface Props {
  user: UserProfile;
  onLogout: () => void;
  onToast: (msg: string, type?: 'info' | 'success' | 'error') => void;
}

type AdminTab = 'overview' | 'coordinators' | 'exams' | 'all_exams' | 'question_sets';
type FilterStatus = 'ALL' | 'PENDING' | 'APPROVED' | 'REJECTED';
type ExamFilterStatus = 'ALL' | 'UPCOMING' | 'PENDING' | 'COMPLETED';

const ADMIN_TABS: AdminTab[] = ['overview', 'coordinators', 'exams', 'all_exams', 'question_sets'];

export const AdminDashboard: React.FC<Props> = ({ user, onLogout, onToast }) => {
  const [tab, setTab] = useState<AdminTab>(() => {
    const saved = localStorage.getItem('scmp_admin_tab') as AdminTab | null;
    return saved && ADMIN_TABS.includes(saved) ? saved : 'overview';
  });

  // Coordinator management state
  const [overview, setOverview] = useState<AdminOverview>({
    total_coordinators: 0,
    approved: 0,
    pending: 0,
    rejected: 0,
    on_hold: 0,
    total_exams: 0,
    active_exams: 0,
    shared_exams: 0,
  });
  const [coordinators, setCoordinators] = useState<CoordinatorSummary[]>([]);
  const [filter, setFilter] = useState<FilterStatus>('ALL');
  const [search, setSearch] = useState('');
  const [debouncedSearch, setDebouncedSearch] = useState('');
  const hasMountedCoordFilter = useRef(false);
  const hasMountedAdminTab = useRef(false);
  const [refreshing, setRefreshing] = useState(false);
  const [detailTarget, setDetailTarget] = useState<CoordinatorSummary | null>(null);
  const [rejectTarget, setRejectTarget] = useState<CoordinatorSummary | null>(null);
  const [rejectReason, setRejectReason] = useState('');
  const [holdTarget, setHoldTarget] = useState<CoordinatorSummary | null>(null);
  const [holdReason, setHoldReason] = useState('');
  const [submitting, setSubmitting] = useState(false);

  // Exam management state
  const [exams, setExams] = useState<Exam[]>([]);
  const [activeExamId, setActiveExamId] = useState<string | null>(null);
  const [examCoords, setExamCoords] = useState<ExamCoordinator[]>([]);
  const [coordSearch, setCoordSearch] = useState('');
  const [batches, setBatches] = useState<Batch[]>([]);
  const [batchDropdownOpen, setBatchDropdownOpen] = useState(false);
  const [batchInput, setBatchInput] = useState('');
  const [typeInput, setTypeInput] = useState<'Main' | 'Mock' | 'Reattempt'>('Main');
  const [dateInput, setDateInput] = useState(() => new Date().toISOString().split('T')[0]);
  const [targetCountInput, setTargetCountInput] = useState('8');
  const [sheetUrlInput, setSheetUrlInput] = useState('');
  const [creatingExam, setCreatingExam] = useState(false);
  const [createExamModalOpen, setCreateExamModalOpen] = useState(false);
  const [sharingExam, setSharingExam] = useState(false);
  const [deleteExamTarget, setDeleteExamTarget] = useState<Exam | null>(null);
  const [deletingExam, setDeletingExam] = useState(false);

  // Student review assignment state
  const EXAM_COORDS_PAGE_SIZE = 8;
  const EXAM_REVIEWS_PAGE_SIZE = 10;
  const [examCoordsPage, setExamCoordsPage] = useState(1);
  const [examReviewsPage, setExamReviewsPage] = useState(1);
  const [examReviews, setExamReviews] = useState<StudentReview[]>([]);
  const [reviewSearch, setReviewSearch] = useState('');
  const [addCoordUserId, setAddCoordUserId] = useState('');
  const [allQuestionSets, setAllQuestionSets] = useState<QuestionSet[]>([]);
  const [editReviewTarget, setEditReviewTarget] = useState<StudentReview | null>(null);
  const [editRevCoordId, setEditRevCoordId] = useState('');
  const [editRevStudentName, setEditRevStudentName] = useState('');
  const [editRevMeetLink, setEditRevMeetLink] = useState('');
  const [editRevTheory, setEditRevTheory] = useState('');
  const [editRevPractical, setEditRevPractical] = useState('');
  const [editRevStartTime, setEditRevStartTime] = useState('');
  const [editRevEndTime, setEditRevEndTime] = useState('');
  const [editRevRecording, setEditRevRecording] = useState('');
  const [editRevResult, setEditRevResult] = useState<'PENDING' | 'PASS' | 'FAIL'>('PENDING');
  const [editRevStatus, setEditRevStatus] = useState<'PENDING' | 'COMPLETED'>('PENDING');
  const [editRevQuestions, setEditRevQuestions] = useState('');
  const [editRevFeedback, setEditRevFeedback] = useState('');
  const [savingEditReview, setSavingEditReview] = useState(false);
  const [liveExams, setLiveExams] = useState<LiveExamProgress[]>([]);
  const [liveSearch, setLiveSearch] = useState('');
  const [studentNamesInput, setStudentNamesInput] = useState('');
  const [assigningStudents, setAssigningStudents] = useState(false);
  const [reviewDetailTarget, setReviewDetailTarget] = useState<StudentReview | null>(null);

  // Question Sets state
  const QS_PAGE_SIZE = 6;
  const [questionSets, setQuestionSets] = useState<QuestionSet[]>([]);
  const [qsPage, setQsPage] = useState(1);
  const [qsTotal, setQsTotal] = useState(0);
  const [qsTotalPages, setQsTotalPages] = useState(1);
  const [qsModalOpen, setQsModalOpen] = useState(false);
  const [qsEditingId, setQsEditingId] = useState<string | null>(null);
  const [qsNameInput, setQsNameInput] = useState('');
  const [qsQuestionsInput, setQsQuestionsInput] = useState<string[]>(['']);
  const [savingQs, setSavingQs] = useState(false);

  // All Exams directory tab state
  const [examStatusFilter, setExamStatusFilter] = useState<ExamFilterStatus>('ALL');
  const [examSearch, setExamSearch] = useState('');
  const [examDetailTarget, setExamDetailTarget] = useState<Exam | null>(null);
  const [examDetailCoords, setExamDetailCoords] = useState<ExamCoordinator[]>([]);
  const [loadingExamDetail, setLoadingExamDetail] = useState(false);
  const [examDetailSearch, setExamDetailSearch] = useState('');
  const [examDetailStatus, setExamDetailStatus] = useState<'ALL' | 'SHARED' | 'INTERESTED' | 'SELECTED'>('ALL');
  const [examDetailSort, setExamDetailSort] = useState<'SLOT' | 'MOST_EXAMS' | 'LEAST_EXAMS'>('SLOT');

  async function loadAll(nextFilter = filter, nextSearch = debouncedSearch) {
    try {
      const [ov, coordRes, examRes, liveRes] = await Promise.all([
        apiRequest<AdminOverview>('/admin/overview'),
        apiRequest<{ coordinators: CoordinatorSummary[] }>(
          `/admin/coordinators?status=${encodeURIComponent(nextFilter)}&search=${encodeURIComponent(nextSearch)}`
        ),
        apiRequest<{ exams: Exam[] }>('/admin/exams'),
        apiRequest<{ live_exams: LiveExamProgress[] }>('/admin/live-exams'),
      ]);
      setOverview(ov);
      setCoordinators(coordRes.coordinators || []);
      setLiveExams(liveRes.live_exams || []);
      const loadedExams = examRes.exams || [];
      setExams(loadedExams);
      if (!activeExamId && loadedExams.length > 0) {
        setActiveExamId(loadedExams[0].id);
      }
    } catch (err: any) {
      onToast(err.message || 'Failed to load admin data.', 'error');
    }
  }

  async function loadCoordinators(nextFilter = filter, nextSearch = debouncedSearch) {
    try {
      const coordRes = await apiRequest<{ coordinators: CoordinatorSummary[] }>(
        `/admin/coordinators?status=${encodeURIComponent(nextFilter)}&search=${encodeURIComponent(nextSearch)}`
      );
      setCoordinators(coordRes.coordinators || []);
    } catch (err: any) {
      onToast(err.message || 'Failed to load coordinators.', 'error');
    }
  }

  async function loadExams() {
    try {
      const examRes = await apiRequest<{ exams: Exam[] }>('/admin/exams');
      const loadedExams = examRes.exams || [];
      setExams(loadedExams);
      if (!activeExamId && loadedExams.length > 0) {
        setActiveExamId(loadedExams[0].id);
      }
    } catch (err: any) {
      onToast(err.message || 'Failed to load exams.', 'error');
    }
  }

  async function loadExamCoords(examId: string) {
    try {
      const res = await apiRequest<{ coordinators: ExamCoordinator[] }>(`/admin/exams/${examId}/coordinators`);
      setExamCoords(res.coordinators || []);
    } catch (err: any) {
      onToast(err.message || 'Failed to load exam coordinators.', 'error');
    }
  }

  async function loadExamReviews(examId: string) {
    try {
      const res = await apiRequest<{ reviews: StudentReview[] }>(`/admin/exams/${examId}/reviews`);
      setExamReviews(res.reviews || []);
    } catch {
      setExamReviews([]);
    }
  }

  async function loadQuestionSets(page = qsPage) {
    try {
      const res = await apiRequest<{
        question_sets: QuestionSet[];
        total: number;
        page: number;
        total_pages: number;
      }>(`/admin/question-sets?page=${page}&limit=${QS_PAGE_SIZE}`);
      setQuestionSets(res.question_sets || []);
      setQsTotal(res.total || 0);
      setQsPage(res.page || page);
      setQsTotalPages(res.total_pages || 1);
    } catch (err: any) {
      onToast(err.message || 'Failed to load question sets.', 'error');
    }
  }

  function openCreateQuestionSet() {
    setQsEditingId(null);
    setQsNameInput(`Set ${(qsTotal || questionSets.length) + 1}`);
    setQsQuestionsInput(['']);
    setQsModalOpen(true);
  }

  function openEditQuestionSet(qs: QuestionSet) {
    setQsEditingId(qs.id);
    setQsNameInput(qs.name);
    setQsQuestionsInput(qs.questions.length > 0 ? [...qs.questions] : ['']);
    setQsModalOpen(true);
  }

  async function handleSaveQuestionSet(e: React.FormEvent) {
    e.preventDefault();
    const cleaned = qsQuestionsInput.map((q) => q.trim()).filter(Boolean);
    if (!qsNameInput.trim()) {
      onToast('Question set name is required.', 'error');
      return;
    }
    if (cleaned.length === 0) {
      onToast('Add at least one question.', 'error');
      return;
    }
    setSavingQs(true);
    try {
      if (qsEditingId) {
        await apiRequest(`/admin/question-sets/${qsEditingId}`, {
          method: 'PUT',
          body: JSON.stringify({ name: qsNameInput.trim(), questions: cleaned }),
        });
        onToast('Question set updated.', 'success');
      } else {
        await apiRequest('/admin/question-sets', {
          method: 'POST',
          body: JSON.stringify({ name: qsNameInput.trim(), questions: cleaned }),
        });
        onToast('Question set created.', 'success');
      }
      setQsModalOpen(false);
      await loadQuestionSets(qsPage);
    } catch (err: any) {
      onToast(err.message || 'Failed to save question set.', 'error');
    } finally {
      setSavingQs(false);
    }
  }

  async function handleDeleteQuestionSet(id: string, name: string) {
    try {
      await apiRequest(`/admin/question-sets/${id}`, { method: 'DELETE' });
      onToast(`Deleted ${name}.`, 'success');
      const nextPage = questionSets.length === 1 && qsPage > 1 ? qsPage - 1 : qsPage;
      await loadQuestionSets(nextPage);
    } catch (err: any) {
      onToast(err.message || 'Failed to delete question set.', 'error');
    }
  }

  async function handleAssignStudents(e: React.FormEvent) {
    e.preventDefault();
    if (!activeExam) return;
    const students = studentNamesInput
      .split(/[\n,]+/)
      .map((s) => s.trim())
      .filter(Boolean);
    if (students.length === 0) {
      onToast('Enter at least one student name.', 'error');
      return;
    }
    setAssigningStudents(true);
    try {
      const res = await apiRequest<{ assigned_count: number; coordinators: number }>(
        `/admin/exams/${activeExam.id}/students/assign`,
        {
          method: 'POST',
          body: JSON.stringify({ students }),
        }
      );
      onToast(`Assigned ${res.assigned_count} student(s) across ${res.coordinators} coordinator(s).`, 'success');
      setStudentNamesInput('');
      await loadExamReviews(activeExam.id);
    } catch (err: any) {
      onToast(err.message || 'Failed to assign students.', 'error');
    } finally {
      setAssigningStudents(false);
    }
  }

  async function handleDeleteExam() {
    if (!deleteExamTarget) return;
    setDeletingExam(true);
    try {
      await apiRequest(`/admin/exams/${deleteExamTarget.id}`, { method: 'DELETE' });
      onToast(`Deleted "${deleteExamTarget.sheet_name}".`, 'success');
      const remaining = exams.filter((e) => e.id !== deleteExamTarget.id);
      setExams(remaining);
      if (activeExamId === deleteExamTarget.id) {
        const nextActive = remaining.find((e) => e.status !== 'COMPLETED');
        setActiveExamId(nextActive ? nextActive.id : null);
      }
      setDeleteExamTarget(null);
    } catch (err: any) {
      onToast(err.message || 'Failed to delete exam.', 'error');
    } finally {
      setDeletingExam(false);
    }
  }

  useEffect(() => {
    const timer = setTimeout(() => {
      setDebouncedSearch(search);
    }, 350);
    return () => clearTimeout(timer);
  }, [search]);

  useEffect(() => {
    loadAll(filter, debouncedSearch);
    apiRequest<{ batches: Batch[] }>('/batches')
      .then((res) => setBatches(res.batches || []))
      .catch(() => {});
    apiRequest<{ question_sets: QuestionSet[] }>('/admin/question-sets?page=1&limit=50')
      .then((res) => setAllQuestionSets(res.question_sets || []))
      .catch(() => {});
  }, []);

  useEffect(() => {
    if (!hasMountedCoordFilter.current) {
      hasMountedCoordFilter.current = true;
      return;
    }
    loadCoordinators(filter, debouncedSearch);
  }, [filter, debouncedSearch]);

  useEffect(() => {
    setExamCoordsPage(1);
  }, [coordSearch]);

  useEffect(() => {
    setExamCoordsPage(1);
    setExamReviewsPage(1);
    if (activeExamId) {
      loadExamCoords(activeExamId);
      loadExamReviews(activeExamId);
      const ex = exams.find((e) => e.id === activeExamId);
      setSheetUrlInput(ex?.spreadsheet_url || '');
    } else {
      setExamCoords([]);
      setExamReviews([]);
    }
  }, [activeExamId]);

  async function refreshCurrentTab() {
    setRefreshing(true);
    try {
      if (tab === 'overview') {
        await loadAll(filter, debouncedSearch);
      } else if (tab === 'coordinators') {
        await loadCoordinators(filter, debouncedSearch);
      } else if (tab === 'exams') {
        await loadExams();
        if (activeExamId) {
          await Promise.all([loadExamCoords(activeExamId), loadExamReviews(activeExamId)]);
        }
      } else if (tab === 'all_exams') {
        await loadExams();
      } else if (tab === 'question_sets') {
        await loadQuestionSets(qsPage);
      }
    } finally {
      setRefreshing(false);
    }
  }

  useEffect(() => {
    localStorage.setItem('scmp_admin_tab', tab);
    if (!hasMountedAdminTab.current) {
      hasMountedAdminTab.current = true;
      if (tab === 'question_sets') {
        loadQuestionSets(1);
      }
      return;
    }
    refreshCurrentTab();
  }, [tab]);

  const activeExams = useMemo(() => exams.filter((e) => e.status !== 'COMPLETED'), [exams]);
  const activeExam = useMemo(
    () => activeExams.find((e) => e.id === activeExamId) || activeExams[0] || null,
    [activeExams, activeExamId]
  );

  function getExamLifecycleStatus(ex: Exam): 'UPCOMING' | 'PENDING' | 'COMPLETED' {
    if (ex.status === 'COMPLETED') return 'COMPLETED';
    const today = new Date().toISOString().split('T')[0];
    return ex.exam_date <= today ? 'PENDING' : 'UPCOMING';
  }

  const filteredAllExams = useMemo(() => {
    const q = examSearch.trim().toLowerCase();
    return exams.filter((ex) => {
      if (examStatusFilter !== 'ALL' && getExamLifecycleStatus(ex) !== examStatusFilter) return false;
      if (!q) return true;
      return (
        ex.sheet_name.toLowerCase().includes(q) ||
        ex.batch_name.toLowerCase().includes(q) ||
        ex.exam_type.toLowerCase().includes(q)
      );
    });
  }, [exams, examStatusFilter, examSearch]);

  async function openExamDetailModal(exam: Exam) {
    setExamDetailTarget(exam);
    setExamDetailCoords([]);
    setLoadingExamDetail(true);
    try {
      const res = await apiRequest<{ coordinators: ExamCoordinator[] }>(`/admin/exams/${exam.id}/coordinators`);
      setExamDetailCoords(res.coordinators || []);
    } catch (err: any) {
      onToast(err.message || 'Failed to load coordinators.', 'error');
    } finally {
      setLoadingExamDetail(false);
    }
  }

  const interestedExamCoords = useMemo(() => {
    const q = coordSearch.trim().toLowerCase();
    return examCoords.filter((ec) => {
      if (ec.rsvp_status !== 'INTERESTED' && ec.rsvp_status !== 'SELECTED') return false;
      if (!q) return true;
      return (
        ec.name.toLowerCase().includes(q) ||
        ec.email.toLowerCase().includes(q) ||
        (ec.batch_name || '').toLowerCase().includes(q)
      );
    });
  }, [examCoords, coordSearch]);

  const approvedCoordinators = useMemo(() => {
    return coordinators.filter((c) => c.status === 'APPROVED');
  }, [coordinators]);

  const assignedMap = useMemo(() => {
    const map: Record<string, ExamCoordinator> = {};
    examCoords.forEach((ec) => {
      map[ec.user_id] = ec;
    });
    return map;
  }, [examCoords]);

  async function handleApprove(id: string) {
    try {
      await apiRequest(`/admin/coordinators/${id}/approve`, { method: 'POST' });
      onToast('Coordinator approved!', 'success');
      const prev = coordinators.find((c) => c.id === id);
      setCoordinators((list) =>
        list
          .map((c) => (c.id === id ? { ...c, status: 'APPROVED' as const, rejection_reason: '' } : c))
          .filter((c) => filter === 'ALL' || c.status === filter)
      );
      if (detailTarget?.id === id) {
        setDetailTarget((d) => (d ? { ...d, status: 'APPROVED', rejection_reason: '' } : d));
      }
      if (prev && prev.status !== 'APPROVED') {
        setOverview((ov) => ({
          ...ov,
          approved: ov.approved + 1,
          pending: prev.status === 'PENDING' ? Math.max(0, ov.pending - 1) : ov.pending,
          rejected: prev.status === 'REJECTED' ? Math.max(0, ov.rejected - 1) : ov.rejected,
        }));
      }
    } catch (err: any) {
      onToast(err.message, 'error');
    }
  }

  async function handleRejectSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!rejectTarget) return;
    const reason = rejectReason.trim();
    if (reason.length < 3) {
      onToast('Please enter a rejection reason (min 3 characters).', 'error');
      return;
    }

    setSubmitting(true);
    try {
      await apiRequest(`/admin/coordinators/${rejectTarget.id}/reject`, {
        method: 'POST',
        body: JSON.stringify({ rejection_reason: reason }),
      });
      const targetId = rejectTarget.id;
      const prevStatus = rejectTarget.status;
      setRejectTarget(null);
      setRejectReason('');
      onToast('Coordinator rejected.', 'info');
      setCoordinators((list) =>
        list
          .map((c) => (c.id === targetId ? { ...c, status: 'REJECTED' as const, rejection_reason: reason } : c))
          .filter((c) => filter === 'ALL' || c.status === filter)
      );
      if (detailTarget?.id === targetId) {
        setDetailTarget((d) => (d ? { ...d, status: 'REJECTED', rejection_reason: reason } : d));
      }
      if (prevStatus !== 'REJECTED') {
        setOverview((ov) => ({
          ...ov,
          rejected: ov.rejected + 1,
          pending: prevStatus === 'PENDING' ? Math.max(0, ov.pending - 1) : ov.pending,
          approved: prevStatus === 'APPROVED' ? Math.max(0, ov.approved - 1) : ov.approved,
        }));
      }
    } catch (err: any) {
      onToast(err.message, 'error');
    } finally {
      setSubmitting(false);
    }
  }

  async function handleHoldSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!holdTarget) return;
    const reason = holdReason.trim();
    if (reason.length < 2) {
      onToast('Please enter a hold reason.', 'error');
      return;
    }

    setSubmitting(true);
    try {
      await apiRequest(`/admin/coordinators/${holdTarget.id}/hold`, {
        method: 'POST',
        body: JSON.stringify({ hold_reason: reason }),
      });
      const targetId = holdTarget.id;
      const wasOnHold = holdTarget.on_hold;
      setHoldTarget(null);
      setHoldReason('');
      onToast('Coordinator placed on hold.', 'info');
      setCoordinators((list) =>
        list.map((c) => (c.id === targetId ? { ...c, on_hold: true, hold_reason: reason } : c))
      );
      if (detailTarget?.id === targetId) {
        setDetailTarget((d) => (d ? { ...d, on_hold: true, hold_reason: reason } : d));
      }
      if (!wasOnHold) {
        setOverview((ov) => ({ ...ov, on_hold: ov.on_hold + 1 }));
      }
    } catch (err: any) {
      onToast(err.message, 'error');
    } finally {
      setSubmitting(false);
    }
  }

  async function handleUnhold(id: string) {
    try {
      await apiRequest(`/admin/coordinators/${id}/unhold`, { method: 'POST' });
      onToast('Coordinator hold removed.', 'success');
      const prev = coordinators.find((c) => c.id === id);
      setCoordinators((list) =>
        list.map((c) => (c.id === id ? { ...c, on_hold: false, hold_reason: '' } : c))
      );
      if (detailTarget?.id === id) {
        setDetailTarget((d) => (d ? { ...d, on_hold: false, hold_reason: '' } : d));
      }
      if (prev?.on_hold) {
        setOverview((ov) => ({ ...ov, on_hold: Math.max(0, ov.on_hold - 1) }));
      }
    } catch (err: any) {
      onToast(err.message, 'error');
    }
  }

  async function handleCreateExam(e: React.FormEvent) {
    e.preventDefault();
    setCreatingExam(true);
    try {
      const res = await apiRequest<{ exam: Exam }>('/admin/exams', {
        method: 'POST',
        body: JSON.stringify({
          batch_name: batchInput,
          exam_type: typeInput,
          exam_date: dateInput,
          target_count: Math.max(1, parseInt(targetCountInput, 10) || 8),
        }),
      });
      setBatchInput('');
      setActiveExamId(res.exam.id);
      setCreateExamModalOpen(false);
      onToast(`Created: ${res.exam.sheet_name}`, 'success');
      await loadExams();
    } catch (err: any) {
      onToast(err.message, 'error');
    } finally {
      setCreatingExam(false);
    }
  }

  async function handleToggleExamCoord(userId: string, selected: boolean) {
    if (!activeExam) return;
    try {
      await apiRequest(`/admin/exams/${activeExam.id}/coordinators`, {
        method: 'POST',
        body: JSON.stringify({ user_id: userId, selected }),
      });
      await Promise.all([loadExamCoords(activeExam.id), loadExams()]);
    } catch (err: any) {
      onToast(err.message, 'error');
    }
  }

  async function handlePublishExam(examId: string) {
    try {
      await apiRequest(`/admin/exams/${examId}/publish`, { method: 'POST' });
      onToast('Exam published to coordinator portals.', 'success');
      await loadExams();
    } catch (err: any) {
      onToast(err.message, 'error');
    }
  }

  async function handleShareExam() {
    if (!activeExam) return;
    setSharingExam(true);
    try {
      const res = await apiRequest<{ spreadsheet_url: string; granted_count: number }>(
        `/admin/exams/${activeExam.id}/share`,
        {
          method: 'POST',
          body: JSON.stringify({ spreadsheet_url: sheetUrlInput.trim() }),
        }
      );
      setSheetUrlInput(res.spreadsheet_url);
      onToast(`Exam shared with ${res.granted_count} coordinator(s)!`, 'success');
      await Promise.all([loadExamCoords(activeExam.id), loadExams()]);
    } catch (err: any) {
      onToast(err.message, 'error');
    } finally {
      setSharingExam(false);
    }
  }

  async function handleMarkCompleted(examId: string) {
    await handleUpdateExamStatus(examId, 'COMPLETED');
  }

  async function handleUpdateExamStatus(examId: string, status: Exam['status']) {
    try {
      await apiRequest(`/admin/exams/${examId}/status`, {
        method: 'PATCH',
        body: JSON.stringify({ status }),
      });
      onToast(`Exam status updated to ${status.replace(/_/g, ' ')}.`, 'success');
      await loadExams();
    } catch (err: any) {
      onToast(err.message, 'error');
    }
  }

  async function handleAssignCoordQuestionSet(userId: string, questionSetId: string) {
    if (!activeExam) return;
    try {
      await apiRequest(`/admin/exams/${activeExam.id}/coordinators/${userId}/question-set`, {
        method: 'PATCH',
        body: JSON.stringify({ question_set_id: questionSetId }),
      });
      onToast('Question set updated for coordinator.', 'success');
      await loadExamCoords(activeExam.id);
    } catch (err: any) {
      onToast(err.message || 'Failed to update question set.', 'error');
    }
  }

  function openEditReviewModal(rev: StudentReview) {
    setEditReviewTarget(rev);
    setEditRevCoordId(rev.coordinator_id);
    setEditRevStudentName(rev.student_name);
    setEditRevMeetLink(rev.meet_link || '');
    setEditRevTheory(rev.theory_score !== null ? String(rev.theory_score) : '');
    setEditRevPractical(rev.practical_score !== null ? String(rev.practical_score) : '');
    setEditRevStartTime(rev.practical_start_time || '');
    setEditRevEndTime(rev.practical_end_time || '');
    setEditRevRecording(rev.recording_link || '');
    setEditRevResult(rev.result || 'PENDING');
    setEditRevStatus(rev.status || 'PENDING');
    setEditRevQuestions(rev.questions_asked || '');
    setEditRevFeedback(rev.feedback || '');
  }

  async function handleSaveAdminReview(e: React.FormEvent) {
    e.preventDefault();
    if (!editReviewTarget || !activeExam) return;
    setSavingEditReview(true);
    try {
      await apiRequest(`/admin/reviews/${editReviewTarget.id}`, {
        method: 'PUT',
        body: JSON.stringify({
          coordinator_id: editRevCoordId,
          student_name: editRevStudentName.trim(),
          meet_link: editRevMeetLink.trim(),
          theory_score: editRevTheory.trim() === '' ? null : parseInt(editRevTheory, 10) || 0,
          practical_score: editRevPractical.trim() === '' ? null : parseInt(editRevPractical, 10) || 0,
          practical_start_time: editRevStartTime.trim(),
          practical_end_time: editRevEndTime.trim(),
          recording_link: editRevRecording.trim(),
          result: editRevResult,
          status: editRevStatus,
          questions_asked: editRevQuestions,
          feedback: editRevFeedback,
        }),
      });
      setEditReviewTarget(null);
      onToast('Student review updated!', 'success');
      await loadExamReviews(activeExam.id);
    } catch (err: any) {
      onToast(err.message || 'Failed to update student review.', 'error');
    } finally {
      setSavingEditReview(false);
    }
  }

  async function handleDeleteAdminReview(reviewId: string, studentName: string) {
    if (!activeExam) return;
    try {
      await apiRequest(`/admin/reviews/${reviewId}`, { method: 'DELETE' });
      setEditReviewTarget(null);
      onToast(`Removed ${studentName} from exam reviews.`, 'success');
      await loadExamReviews(activeExam.id);
    } catch (err: any) {
      onToast(err.message || 'Failed to delete student review.', 'error');
    }
  }

  async function handleBulkToggleExamCoords(selectAll: boolean) {
    if (!activeExam) return;
    const targets = approvedCoordinators.filter((c) => {
      const entry = assignedMap[c.id];
      if (selectAll) {
        return !c.on_hold && !entry;
      }
      return Boolean(entry) && !entry.access_granted;
    });
    if (targets.length === 0) return;

    try {
      await Promise.all(
        targets.map((c) =>
          apiRequest(`/admin/exams/${activeExam.id}/coordinators`, {
            method: 'POST',
            body: JSON.stringify({ user_id: c.id, selected: selectAll }),
          })
        )
      );
      await Promise.all([loadExamCoords(activeExam.id), loadExams()]);
      onToast(
        selectAll ? `Selected ${targets.length} coordinator(s).` : `Deselected ${targets.length} coordinator(s).`,
        'success'
      );
    } catch (err: any) {
      onToast(err.message || 'Bulk update failed.', 'error');
    }
  }

  const examBadge = (status: Exam['status']) => {
    const styles: Record<string, string> = {
      OPEN: 'bg-indigo-500/15 text-indigo-300 border-indigo-500/30',
      PUBLISHED: 'bg-sky-500/15 text-sky-300 border-sky-500/30',
      READY_FOR_APPROVAL: 'bg-amber-500/15 text-amber-300 border-amber-500/30',
      FULLY_STAFFED: 'bg-emerald-500/15 text-emerald-300 border-emerald-500/30',
      SHARED: 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30',
      COMPLETED: 'bg-slate-800 text-slate-300 border-slate-700',
    };
    return (
      <span className={`inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold border ${styles[status] || ''}`}>
        {status.replace(/_/g, ' ')}
      </span>
    );
  };

  const renderPaginationBar = (
    page: number,
    totalItems: number,
    pageSize: number,
    onPageChange: (p: number) => void,
    unit: string
  ) => {
    const totalPages = Math.max(1, Math.ceil(totalItems / pageSize));
    if (totalPages <= 1) return null;
    const safePage = Math.min(page, totalPages);
    return (
      <div className="flex flex-wrap items-center justify-between gap-3 pt-3">
        <div className="text-xs text-slate-400">
          Showing <strong className="text-white">{(safePage - 1) * pageSize + 1}</strong>–
          <strong className="text-white">{Math.min(safePage * pageSize, totalItems)}</strong> of{' '}
          <strong className="text-white">{totalItems}</strong> {unit}
        </div>
        <div className="flex items-center gap-1.5">
          <button
            type="button"
            disabled={safePage <= 1}
            onClick={() => onPageChange(safePage - 1)}
            className="px-3 py-1 rounded-lg bg-[#121622] border border-slate-800 hover:border-slate-700 disabled:opacity-40 text-xs font-semibold text-slate-200"
          >
            Previous
          </button>
          {Array.from({ length: totalPages }, (_, i) => i + 1).map((p) => (
            <button
              key={p}
              type="button"
              onClick={() => onPageChange(p)}
              className={`w-7 h-7 rounded-lg text-xs font-semibold border transition-colors ${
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
            onClick={() => onPageChange(safePage + 1)}
            className="px-3 py-1 rounded-lg bg-[#121622] border border-slate-800 hover:border-slate-700 disabled:opacity-40 text-xs font-semibold text-slate-200"
          >
            Next
          </button>
        </div>
      </div>
    );
  };

  const navBtn = (id: AdminTab, icon: string, label: string, badge?: number) => {
    const active = tab === id;
    return (
      <button
        onClick={() => setTab(id)}
        className={`w-full flex items-center justify-between px-3.5 py-2.5 rounded-xl text-sm font-medium transition-all ${
          active
            ? 'bg-indigo-600/20 text-indigo-300 border border-indigo-500/40'
            : 'text-slate-400 border border-transparent hover:bg-[#121622] hover:text-slate-200'
        }`}
      >
        <span className="flex items-center gap-2.5">
          <span className={`material-symbols-outlined text-lg ${active ? 'text-indigo-400' : 'text-slate-400'}`}>
            {icon}
          </span>
          <span>{label}</span>
        </span>
        {badge && badge > 0 ? (
          <span className="px-2 py-0.5 rounded-full text-[11px] bg-amber-500/20 text-amber-300 font-bold">
            {badge}
          </span>
        ) : null}
      </button>
    );
  };

  const filterBtn = (f: FilterStatus, label: string) => (
    <button
      onClick={() => setFilter(f)}
      className={`px-3.5 py-1.5 rounded-full text-xs font-semibold border transition-all ${
        filter === f
          ? 'bg-indigo-600 border-indigo-500 text-white'
          : 'bg-[#121622] border-slate-800 text-slate-400 hover:text-white'
      }`}
    >
      {label}
    </button>
  );

  return (
    <div className="min-h-screen flex flex-col lg:flex-row bg-[#090b10] text-slate-100">
      {/* Sidebar */}
      <aside className="w-full lg:w-64 bg-[#0a0d14] border-b lg:border-b-0 lg:border-r border-slate-800/80 p-5 flex flex-col justify-between">
        <div>
          <div className="flex items-center gap-3 pb-5 mb-5 border-b border-slate-800/70">
            <div className="w-10 h-10 rounded-lg bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-indigo-400">
              <span className="material-symbols-outlined text-2xl">admin_panel_settings</span>
            </div>
            <div className="min-w-0">
              <div className="text-[11px] font-semibold uppercase tracking-widest text-indigo-400">ADMIN PORTAL</div>
              <div className="text-sm font-bold text-white truncate">{user.name}</div>
            </div>
          </div>

          <nav className="flex lg:flex-col gap-2">
            {navBtn('overview', 'dashboard', 'Overview')}
            {navBtn('coordinators', 'group', 'Coordinators', overview.pending)}
            {navBtn('exams', 'assignment', 'Exam Management', overview.active_exams)}
            {navBtn('all_exams', 'fact_check', 'All Exams', overview.total_exams)}
            {navBtn('question_sets', 'quiz', 'Question Sets', qsTotal || undefined)}
          </nav>
        </div>

        <div className="mt-6 pt-4 border-t border-slate-800/70 space-y-2">
          <button
            type="button"
            disabled={refreshing}
            onClick={refreshCurrentTab}
            className="w-full flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl text-sm font-medium text-slate-300 hover:bg-[#121622] border border-slate-800/80 disabled:opacity-50 transition-all"
          >
            <span className={`material-symbols-outlined text-lg text-indigo-400 ${refreshing ? 'animate-spin' : ''}`}>
              refresh
            </span>
            <span>{refreshing ? 'Refreshing...' : 'Refresh'}</span>
          </button>
          <button
            onClick={onLogout}
            className="w-full flex items-center gap-2.5 px-3.5 py-2.5 rounded-xl text-sm font-medium text-rose-400 hover:bg-rose-950/30 border border-transparent hover:border-rose-500/20 transition-all"
          >
            <span className="material-symbols-outlined text-lg">logout</span>
            <span>Logout</span>
          </button>
        </div>
      </aside>

      {/* Main Workspace */}
      <main className="flex-1 p-5 sm:p-7 lg:p-9 max-w-7xl w-full mx-auto">
        {tab === 'overview' && (
          <div className="space-y-6">
            <div>
              <h1 className="font-display text-2xl font-bold text-white tracking-tight">Admin Overview</h1>
              <p className="text-sm text-slate-400 mt-1">
                Centralized monitoring of coordinators, approvals, and Foundation examinations.
              </p>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 xl:grid-cols-4 gap-4">
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                <div className="text-xs text-slate-400 uppercase font-semibold">Total Coordinators</div>
                <div className="font-display text-3xl font-bold text-white mt-2">{overview.total_coordinators}</div>
                <div className="text-xs text-slate-500 mt-1">
                  {overview.approved} approved &bull; {overview.on_hold} on hold
                </div>
              </div>
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                <div className="text-xs text-slate-400 uppercase font-semibold">Pending Approvals</div>
                <div className="font-display text-3xl font-bold text-amber-300 mt-2">{overview.pending}</div>
                <button
                  onClick={() => {
                    setFilter('PENDING');
                    setTab('coordinators');
                  }}
                  className="text-xs text-indigo-400 hover:underline mt-1"
                >
                  Review requests &rarr;
                </button>
              </div>
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                <div className="text-xs text-slate-400 uppercase font-semibold">Active Exams</div>
                <div className="font-display text-3xl font-bold text-indigo-400 mt-2">{overview.active_exams}</div>
                <button
                  onClick={() => setTab('exams')}
                  className="text-xs text-indigo-400 hover:underline mt-1"
                >
                  Manage exams &rarr;
                </button>
              </div>
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                <div className="text-xs text-slate-400 uppercase font-semibold">Shared / Completed</div>
                <div className="font-display text-3xl font-bold text-emerald-400 mt-2">{overview.shared_exams}</div>
                <div className="text-xs text-slate-500 mt-1">Total exams: {overview.total_exams}</div>
              </div>
            </div>

            <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                <div className="flex items-center justify-between mb-4">
                  <h2 className="font-display text-base font-bold text-white">Recent Coordinator Requests</h2>
                  <button onClick={() => setTab('coordinators')} className="text-xs text-indigo-400 hover:underline">
                    View all
                  </button>
                </div>
                {coordinators.slice(0, 5).map((c) => (
                  <div
                    key={c.id}
                    className="flex items-center justify-between py-2.5 border-b border-slate-800/60 last:border-0 text-sm"
                  >
                    <div>
                      <div className="font-medium text-white">{c.name}</div>
                      <div className="text-xs text-slate-400">
                        {c.batch_name || '—'} &bull; {c.registration_type}
                      </div>
                    </div>
                    <StatusBadge status={c.status} />
                  </div>
                ))}
                {coordinators.length === 0 && <div className="text-sm text-slate-500 py-4">No coordinators yet.</div>}
              </div>

              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                <div className="flex items-center justify-between mb-4">
                  <h2 className="font-display text-base font-bold text-white">Recent Exams</h2>
                  <button onClick={() => setTab('exams')} className="text-xs text-indigo-400 hover:underline">
                    Manage all
                  </button>
                </div>
                {exams.slice(0, 5).map((ex) => (
                  <div
                    key={ex.id}
                    onClick={() => {
                      setActiveExamId(ex.id);
                      setTab('exams');
                    }}
                    className="flex items-center justify-between py-2.5 border-b border-slate-800/60 last:border-0 text-sm cursor-pointer hover:bg-[#121622] px-2 rounded-lg"
                  >
                    <div>
                      <div className="font-medium text-white">{ex.sheet_name}</div>
                      <div className="text-xs text-slate-400">
                        Coordinators: {ex.selected_count} / {ex.target_count}
                      </div>
                    </div>
                    {ex.status !== 'FULLY_STAFFED' && examBadge(ex.status)}
                  </div>
                ))}
                {exams.length === 0 && <div className="text-sm text-slate-500 py-4">No exams created yet.</div>}
              </div>
            </div>

            {/* Live & Active Exams Progress */}
            <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5 space-y-4">
              <div className="flex flex-wrap items-center justify-between gap-3">
                <div>
                  <h2 className="font-display text-base font-bold text-white">
                    Exams Happening Now &amp; Coordinator Progress
                  </h2>
                  <p className="text-xs text-slate-400 mt-0.5">
                    Live overview of active exams, assigned question sets, Meet link readiness, and student review completion.
                  </p>
                </div>
                <div className="flex items-center gap-3 w-full sm:w-auto">
                  <input
                    type="text"
                    placeholder="Search coordinator or exam..."
                    value={liveSearch}
                    onChange={(e) => setLiveSearch(e.target.value)}
                    className="w-full sm:w-64 px-3 py-1.5 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white placeholder-slate-500"
                  />
                  <span className="text-xs text-slate-400 whitespace-nowrap">
                    Active: <strong className="text-white">{liveExams.length}</strong>
                  </span>
                </div>
              </div>

              {(() => {
                const q = liveSearch.trim().toLowerCase();
                const filteredLive = !q
                  ? liveExams
                  : liveExams
                      .map((le) => {
                        const examMatch =
                          le.sheet_name.toLowerCase().includes(q) ||
                          le.batch_name.toLowerCase().includes(q);
                        const matchingCoords = le.coordinators.filter(
                          (c) =>
                            c.coordinator_name.toLowerCase().includes(q) ||
                            c.coordinator_email.toLowerCase().includes(q) ||
                            c.question_set_name.toLowerCase().includes(q)
                        );
                        if (examMatch) return le;
                        if (matchingCoords.length > 0) return { ...le, coordinators: matchingCoords };
                        return null;
                      })
                      .filter((x): x is LiveExamProgress => Boolean(x));

                if (filteredLive.length === 0) {
                  return (
                    <div className="py-6 text-center text-sm text-slate-500">
                      {q ? 'No matching coordinators or exams found.' : 'No active or ongoing exams right now.'}
                    </div>
                  );
                }

                return (
                <div className="space-y-4">
                  {filteredLive.map((le) => {
                    const pct =
                      le.total_students > 0
                        ? Math.round((le.completed_students / le.total_students) * 100)
                        : 0;
                    return (
                      <div
                        key={le.exam_id}
                        className="rounded-xl bg-[#121622] border border-slate-800 p-4 space-y-3"
                      >
                        <div className="flex flex-wrap items-start justify-between gap-3">
                          <div>
                            <div className="flex flex-wrap items-center gap-2">
                              <h3 className="text-sm font-bold text-white">{le.sheet_name}</h3>
                              {le.is_today && (
                                <span className="px-2 py-0.5 rounded-full text-[10px] font-bold bg-emerald-500/15 text-emerald-300 border border-emerald-500/30">
                                  HAPPENING NOW
                                </span>
                              )}
                              {le.status !== 'FULLY_STAFFED' && examBadge(le.status as Exam['status'])}
                            </div>
                            <div className="text-xs text-slate-400 mt-1 flex flex-wrap gap-3">
                              <span>
                                Coordinators: <strong className="text-slate-200">{le.total_coordinators}</strong>
                              </span>
                              <span>
                                Students:{' '}
                                <strong className="text-emerald-400">{le.completed_students}</strong> completed &bull;{' '}
                                <strong className="text-amber-300">{le.pending_students}</strong> pending /{' '}
                                <strong className="text-slate-200">{le.total_students}</strong> total
                              </span>
                              <span>
                                Meet Links: <strong className="text-indigo-300">{le.meet_ready_students}</strong> /{' '}
                                {le.total_students}
                              </span>
                            </div>
                          </div>
                          <button
                            type="button"
                            onClick={() => {
                              setActiveExamId(le.exam_id);
                              setTab('exams');
                            }}
                            className="px-3 py-1.5 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/30 text-indigo-300 text-xs font-semibold"
                          >
                            Manage Exam &rarr;
                          </button>
                        </div>

                        {le.total_students > 0 && (
                          <div className="w-full h-1.5 rounded-full bg-slate-800 overflow-hidden">
                            <div
                              className="h-full bg-emerald-500 transition-all"
                              style={{ width: `${pct}%` }}
                            />
                          </div>
                        )}

                        {le.coordinators.length > 0 && (
                          <div className="overflow-x-auto border border-slate-800/80 rounded-lg">
                            <table className="w-full text-left border-collapse">
                              <thead>
                                <tr className="border-b border-slate-800 text-[11px] uppercase tracking-wider text-slate-400 bg-[#0d1017]">
                                  <th className="py-2 px-3">Coordinator</th>
                                  <th className="py-2 px-3">Question Set</th>
                                  <th className="py-2 px-3">Meet Link</th>
                                  <th className="py-2 px-3 text-right">Assigned</th>
                                  <th className="py-2 px-3 text-right">Completed</th>
                                  <th className="py-2 px-3 text-right">Pending</th>
                                </tr>
                              </thead>
                              <tbody className="divide-y divide-slate-800/70 text-xs">
                                {le.coordinators.map((cp) => (
                                  <tr key={cp.coordinator_id} className="hover:bg-white/[0.02]">
                                    <td className="py-2 px-3">
                                      <div className="font-medium text-white">{cp.coordinator_name}</div>
                                      <div className="text-[11px] text-slate-500">{cp.coordinator_email}</div>
                                    </td>
                                    <td className="py-2 px-3">
                                      {cp.question_set_name ? (
                                        <span className="px-2 py-0.5 rounded bg-indigo-500/15 text-indigo-300 border border-indigo-500/30 text-[11px] font-semibold">
                                          {cp.question_set_name}
                                        </span>
                                      ) : (
                                        <span className="text-slate-500">Not assigned</span>
                                      )}
                                    </td>
                                    <td className="py-2 px-3">
                                      {cp.meet_link ? (
                                        <a
                                          href={cp.meet_link}
                                          target="_blank"
                                          rel="noopener noreferrer"
                                          className="text-emerald-400 hover:underline font-medium"
                                        >
                                          Ready &#8599;
                                        </a>
                                      ) : (
                                        <span className="text-amber-400">Pending</span>
                                      )}
                                    </td>
                                    <td className="py-2 px-3 text-right text-slate-200 font-semibold">
                                      {cp.assigned_students}
                                    </td>
                                    <td className="py-2 px-3 text-right text-emerald-400 font-semibold">
                                      {cp.completed_students}
                                    </td>
                                    <td className="py-2 px-3 text-right text-amber-300 font-semibold">
                                      {cp.pending_students}
                                    </td>
                                  </tr>
                                ))}
                              </tbody>
                            </table>
                          </div>
                        )}
                      </div>
                    );
                  })}
                </div>
                );
              })()}
            </div>
          </div>
        )}

        {tab === 'coordinators' && (
          <div className="space-y-6">
            <div>
              <h1 className="font-display text-2xl font-bold text-white tracking-tight">Coordinator Management</h1>
              <p className="text-sm text-slate-400 mt-1">
                Review registrations, approve/reject applicants, and manage coordinator holds.
              </p>
            </div>

            <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
              <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
                <div className="flex flex-wrap gap-2">
                  {filterBtn('ALL', 'All')}
                  {filterBtn('PENDING', 'Pending')}
                  {filterBtn('APPROVED', 'Approved')}
                  {filterBtn('REJECTED', 'Rejected')}
                </div>
                <input
                  type="text"
                  placeholder="Search name, email, phone, batch..."
                  value={search}
                  onChange={(e) => setSearch(e.target.value)}
                  className="w-full sm:w-72 px-3.5 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>

              <div className="overflow-x-auto rounded-xl border border-slate-800">
                <table className="w-full text-left border-collapse">
                  <thead className="bg-[#121622] text-[11px] uppercase tracking-wider text-slate-400">
                    <tr>
                      <th className="py-3 px-4">Name</th>
                      <th className="py-3 px-4">Email</th>
                      <th className="py-3 px-4">Phone</th>
                      <th className="py-3 px-4">Batch</th>
                      <th className="py-3 px-4">Registration Type</th>
                      <th className="py-3 px-4">Status</th>
                      <th className="py-3 px-4 text-right">Action</th>
                    </tr>
                  </thead>
                  <tbody>
                    {coordinators.length === 0 ? (
                      <tr>
                        <td colSpan={7} className="py-10 text-center text-slate-500 text-sm">
                          No coordinator registrations found.
                        </td>
                      </tr>
                    ) : (
                      coordinators.map((c) => (
                        <tr key={c.id} className="border-b border-slate-800/70 hover:bg-slate-800/30 text-sm">
                          <td className="py-3 px-4 font-medium text-white">
                            <div className="flex items-center gap-2">
                              <span>{c.name}</span>
                              {c.on_hold && (
                                <span
                                  title={`Hold Reason: ${c.hold_reason}`}
                                  className="px-2 py-0.5 rounded-full text-[10px] font-bold bg-amber-500/20 text-amber-300 border border-amber-500/40 cursor-help"
                                >
                                  HOLD
                                </span>
                              )}
                            </div>
                          </td>
                          <td className="py-3 px-4 text-slate-400">{c.email}</td>
                          <td className="py-3 px-4 text-slate-400">{c.phone}</td>
                          <td className="py-3 px-4">
                            <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 text-xs">
                              {c.batch_name || '—'}
                            </span>
                          </td>
                          <td className="py-3 px-4 text-xs text-slate-400">{c.registration_type}</td>
                          <td className="py-3 px-4">
                            <StatusBadge status={c.status} />
                          </td>
                          <td className="py-3 px-4 text-right space-x-1.5 whitespace-nowrap">
                            <button
                              onClick={() => setDetailTarget(c)}
                              className="px-2.5 py-1 rounded-lg border border-slate-700 text-xs text-slate-300 hover:bg-slate-800"
                            >
                              Details
                            </button>
                            {c.status === 'PENDING' && (
                              <>
                                <button
                                  onClick={() => handleApprove(c.id)}
                                  className="px-2.5 py-1 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-xs font-semibold text-white"
                                >
                                  Approve
                                </button>
                                <button
                                  onClick={() => {
                                    setRejectTarget(c);
                                    setRejectReason('');
                                  }}
                                  className="px-2.5 py-1 rounded-lg bg-rose-600/80 hover:bg-rose-500 text-xs font-semibold text-white"
                                >
                                  Reject
                                </button>
                              </>
                            )}
                            {c.status === 'APPROVED' &&
                              (c.on_hold ? (
                                <button
                                  onClick={() => handleUnhold(c.id)}
                                  className="px-2.5 py-1 rounded-lg border border-amber-500/40 text-amber-300 text-xs font-semibold hover:bg-amber-500/10"
                                >
                                  Unhold
                                </button>
                              ) : (
                                <button
                                  onClick={() => {
                                    setHoldTarget(c);
                                    setHoldReason('');
                                  }}
                                  className="px-2.5 py-1 rounded-lg border border-slate-700 text-xs text-slate-300 hover:bg-slate-800"
                                >
                                  Hold
                                </button>
                              ))}
                          </td>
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
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h1 className="font-display text-2xl font-bold text-white tracking-tight">Exam Management</h1>
                <p className="text-sm text-slate-400 mt-1">
                  Select an active exam to manage coordinators, share spreadsheets, and assign student reviews.
                </p>
              </div>
              <button
                type="button"
                onClick={() => setCreateExamModalOpen(true)}
                className="px-4 py-2.5 rounded-xl bg-indigo-600 hover:bg-indigo-500 text-xs font-semibold text-white inline-flex items-center gap-1.5 shadow-lg shadow-indigo-600/20"
              >
                <span className="material-symbols-outlined text-base">add</span>
                Create New Exam
              </button>
            </div>

            <div className="grid grid-cols-1 xl:grid-cols-12 gap-5 items-start">
              {/* Left: Active Exams Selector */}
              <div className="xl:col-span-4 space-y-5">
                <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                  <div className="text-xs font-bold uppercase tracking-wider text-slate-400 mb-3">
                    Active Exams ({activeExams.length})
                  </div>
                  <div className="space-y-2 max-h-[600px] overflow-y-auto pr-1">
                    {activeExams.length === 0 ? (
                      <div className="text-sm text-slate-500 py-4 text-center">No active exams. Click &ldquo;Create New Exam&rdquo; above or view completed exams in All Exams.</div>
                    ) : (
                      activeExams.map((ex) => (
                        <div
                          key={ex.id}
                          onClick={() => setActiveExamId(ex.id)}
                          className={`p-3 rounded-xl border cursor-pointer transition-all ${
                            activeExam && ex.id === activeExam.id
                              ? 'bg-indigo-600/15 border-indigo-500/50'
                              : 'bg-[#121622] border-slate-800 hover:border-slate-700'
                          }`}
                        >
                          <div className="flex items-start justify-between gap-2">
                            <div className="text-xs font-semibold text-white">{ex.sheet_name}</div>
                            <div className="flex items-center gap-1.5 shrink-0">
                              {ex.status !== 'FULLY_STAFFED' && examBadge(ex.status)}
                              <button
                                type="button"
                                title="Delete Exam"
                                onClick={(e) => {
                                  e.stopPropagation();
                                  setDeleteExamTarget(ex);
                                }}
                                className="p-0.5 rounded text-slate-400 hover:text-rose-400 hover:bg-rose-500/10 transition-colors"
                              >
                                <span className="material-symbols-outlined text-[15px]">close</span>
                              </button>
                            </div>
                          </div>
                          <div className="text-[11px] text-slate-400 mt-1.5">
                            Selected: <strong>{ex.selected_count}</strong> / {ex.target_count}
                          </div>
                        </div>
                      ))
                    )}
                  </div>
                </div>
              </div>

              {/* Right: Active Exam Workspace */}
              <div className="xl:col-span-8 rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
                {!activeExam ? (
                  <div className="py-16 text-center text-slate-500 text-sm">
                    Select an exam from the left or create a new one.
                  </div>
                ) : (
                  <div className="space-y-5">
                    <div className="flex flex-wrap items-start justify-between gap-3 pb-4 border-b border-slate-800">
                      <div>
                        <h2 className="font-display text-lg font-bold text-white">{activeExam.sheet_name}</h2>
                        <div className="text-xs text-slate-400 mt-1 flex items-center gap-2">
                          <span>
                            Selected: <strong>{activeExam.selected_count}</strong> / {activeExam.target_count}
                          </span>
                          {activeExam.status !== 'FULLY_STAFFED' && examBadge(activeExam.status)}
                        </div>
                      </div>
                      <div className="flex flex-wrap items-center gap-2">
                        <select
                          aria-label="Update exam status"
                          value={activeExam.status}
                          onChange={(e) => handleUpdateExamStatus(activeExam.id, e.target.value as Exam['status'])}
                          className="px-2.5 py-1.5 rounded-lg bg-[#121622] border border-slate-700 text-xs font-semibold text-slate-200"
                        >
                          <option value="OPEN">OPEN</option>
                          <option value="PUBLISHED">PUBLISHED</option>
                          <option value="READY_FOR_APPROVAL">READY FOR APPROVAL</option>
                          <option value="SHARED">SHARED</option>
                          <option value="COMPLETED">COMPLETED</option>
                        </select>
                        {activeExam.status === 'OPEN' && (
                          <button
                            onClick={() => handlePublishExam(activeExam.id)}
                            className="px-3 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-xs font-semibold text-white"
                          >
                            Publish Exam
                          </button>
                        )}
                        {activeExam.spreadsheet_url && (
                          <a
                            href={activeExam.spreadsheet_url}
                            target="_blank"
                            rel="noreferrer"
                            className="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-xs font-semibold text-white"
                          >
                            Open Sheet &#8599;
                          </a>
                        )}
                        {activeExam.status === 'SHARED' && (
                          <button
                            onClick={() => handleMarkCompleted(activeExam.id)}
                            className="px-3 py-1.5 rounded-lg border border-slate-700 text-xs font-semibold text-slate-300 hover:bg-slate-800"
                          >
                            Mark Completed
                          </button>
                        )}
                      </div>
                    </div>

                    {/* Coordinator Announcement Message */}
                    {(() => {
                      const dParts = activeExam.exam_date.split('-');
                      const displayDate = dParts.length === 3 ? `${dParts[2]}-${dParts[1]}-${dParts[0]}` : activeExam.exam_date;
                      const announcementMsg =
                        `📢 *Foundation ${activeExam.exam_type} Exam — ${activeExam.batch_name} (${displayDate})*\n\n` +
                        `We need *${activeExam.target_count} Foundation Coordinators* for the upcoming exam on *${displayDate}*.\n\n` +
                        `Please open the Student Coordinator Portal and mark yourself as *Interested* to claim your slot:\n` +
                        `👉 ${window.location.origin}`;
                      return (
                        <div className="rounded-xl bg-[#121622] border border-slate-800 p-4">
                          <div className="flex flex-wrap items-center justify-between gap-2 mb-2">
                            <span className="text-[11px] font-bold uppercase tracking-wider text-indigo-400">
                              Coordinator Announcement Message
                            </span>
                            <button
                              type="button"
                              onClick={() => {
                                navigator.clipboard.writeText(announcementMsg);
                                onToast('Announcement message copied!', 'success');
                              }}
                              className="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/30 text-indigo-300 text-xs font-semibold"
                            >
                              <span className="material-symbols-outlined text-[15px]">content_copy</span>
                              Copy Message
                            </button>
                          </div>
                          <pre className="whitespace-pre-wrap font-sans text-xs text-slate-300 leading-relaxed">
                            {announcementMsg}
                          </pre>
                        </div>
                      );
                    })()}

                    {/* Interested Coordinators */}
                    <div className="flex flex-wrap items-center justify-between gap-3">
                      <div className="text-xs font-bold uppercase tracking-wider text-slate-400">
                        2. Interested Coordinators ({interestedExamCoords.length})
                      </div>
                      <div className="flex flex-wrap items-center gap-2 w-full sm:w-auto">
                        <select
                          value={addCoordUserId}
                          onChange={(e) => setAddCoordUserId(e.target.value)}
                          className="w-full sm:w-52 px-3 py-1.5 rounded-lg bg-[#121622] border border-slate-800 text-xs text-slate-200"
                        >
                          <option value="">+ Add coordinator...</option>
                          {approvedCoordinators
                            .filter((c) => !c.on_hold && !assignedMap[c.id])
                            .map((c) => (
                              <option key={c.id} value={c.id}>
                                {c.name} ({c.batch_name || 'No Batch'})
                              </option>
                            ))}
                        </select>
                        <button
                          type="button"
                          disabled={!addCoordUserId}
                          onClick={async () => {
                            if (!addCoordUserId) return;
                            await handleToggleExamCoord(addCoordUserId, true);
                            setAddCoordUserId('');
                          }}
                          className="px-3 py-1.5 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-40 text-xs font-semibold text-white"
                        >
                          Add
                        </button>
                        <input
                          type="text"
                          placeholder="Search interested coordinator..."
                          value={coordSearch}
                          onChange={(e) => setCoordSearch(e.target.value)}
                          className="w-full sm:w-52 px-3 py-1.5 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                        />
                      </div>
                    </div>

                    <div className="max-h-72 overflow-y-auto rounded-xl border border-slate-800">
                      <table className="w-full text-left border-collapse">
                        <thead className="bg-[#121622] text-[11px] uppercase tracking-wider text-slate-400 sticky top-0">
                          <tr>
                            <th className="py-2.5 px-4 w-16">Slot</th>
                            <th className="py-2.5 px-4">Coordinator</th>
                            <th className="py-2.5 px-4">Batch</th>
                            <th className="py-2.5 px-4 text-right">Status</th>
                          </tr>
                        </thead>
                        <tbody>
                          {interestedExamCoords.length === 0 ? (
                            <tr>
                              <td colSpan={4} className="py-8 text-center text-slate-500 text-xs">
                                No coordinators have marked themselves as interested for this exam yet.
                              </td>
                            </tr>
                          ) : (
                            interestedExamCoords
                              .slice(
                                (examCoordsPage - 1) * EXAM_COORDS_PAGE_SIZE,
                                examCoordsPage * EXAM_COORDS_PAGE_SIZE
                              )
                              .map((ec, idx) => {
                              const isGranted = Boolean(ec.access_granted);
                              const rowOffset = (examCoordsPage - 1) * EXAM_COORDS_PAGE_SIZE;
                              return (
                                <tr
                                  key={ec.id}
                                  className="border-b border-slate-800/60 last:border-0 hover:bg-[#121622] text-sm"
                                >
                                  <td className="py-2.5 px-4 text-xs font-semibold text-slate-400">
                                    #{ec.slot_order > 0 ? ec.slot_order : rowOffset + idx + 1}
                                  </td>
                                  <td className="py-2.5 px-4">
                                    <div className="font-medium text-white">{ec.name}</div>
                                    <div className="text-xs text-slate-400 flex flex-wrap items-center gap-2 mt-0.5">
                                      <span>{ec.email}</span>
                                      <span className="px-1.5 py-0.5 rounded bg-slate-800 text-slate-300 text-[10px] font-semibold">
                                        {ec.exams_taken ?? 0} exam(s) taken
                                      </span>
                                      {allQuestionSets.length > 0 && (
                                        <select
                                          aria-label={`Question set for ${ec.name}`}
                                          value={
                                            allQuestionSets.find((qs) => qs.name === ec.question_set_name)?.id || ''
                                          }
                                          onChange={(e) => handleAssignCoordQuestionSet(ec.user_id, e.target.value)}
                                          className="px-1.5 py-0.5 rounded bg-[#0d1017] border border-indigo-500/30 text-indigo-300 text-[10px] font-semibold"
                                        >
                                          <option value="">No Question Set</option>
                                          {allQuestionSets.map((qs) => (
                                            <option key={qs.id} value={qs.id}>
                                              {qs.name}
                                            </option>
                                          ))}
                                        </select>
                                      )}
                                    </div>
                                  </td>
                                  <td className="py-2.5 px-4">
                                    <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 text-xs">
                                      {ec.batch_name || '—'}
                                    </span>
                                  </td>
                                  <td className="py-2.5 px-4 text-right space-x-2">
                                    {isGranted ? (
                                      <span className="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
                                        Shared
                                      </span>
                                    ) : (
                                      <>
                                        <span className="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-indigo-500/15 text-indigo-300 border border-indigo-500/30">
                                          {ec.rsvp_status === 'INTERESTED' ? 'Interested' : 'Selected'}
                                        </span>
                                        <button
                                          type="button"
                                          onClick={() => handleToggleExamCoord(ec.user_id, false)}
                                          className="px-2 py-0.5 rounded-md border border-slate-700 hover:bg-slate-800 text-[11px] text-slate-300"
                                        >
                                          Remove
                                        </button>
                                      </>
                                    )}
                                  </td>
                                </tr>
                              );
                            })
                          )}
                        </tbody>
                      </table>
                    </div>
                    {renderPaginationBar(
                      examCoordsPage,
                      interestedExamCoords.length,
                      EXAM_COORDS_PAGE_SIZE,
                      setExamCoordsPage,
                      'coordinators'
                    )}

                    {/* Share Bar */}
                    <div className="pt-4 border-t border-slate-800 space-y-3">
                      <div>
                        <label className="block text-xs text-slate-400 mb-1">
                          Google Spreadsheet URL (optional — leave blank to auto-generate record URL)
                        </label>
                        <div className="flex flex-wrap gap-2">
                          <div className="relative flex-1 min-w-[220px]">
                            <input
                              type="url"
                              value={sheetUrlInput}
                              readOnly={activeExam.status === 'COMPLETED'}
                              onChange={(e) => setSheetUrlInput(e.target.value)}
                              placeholder="https://docs.google.com/spreadsheets/d/..."
                              className="w-full pl-3.5 pr-9 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                            />
                            {sheetUrlInput && (
                              <button
                                type="button"
                                title="Copy Spreadsheet URL"
                                onClick={() => {
                                  navigator.clipboard.writeText(sheetUrlInput);
                                  onToast('Spreadsheet URL copied!', 'success');
                                }}
                                className="absolute right-2 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white p-1 rounded"
                              >
                                <span className="material-symbols-outlined text-[16px]">content_copy</span>
                              </button>
                            )}
                          </div>
                          {activeExam.status === 'COMPLETED' ? (
                            <span className="inline-flex items-center gap-1.5 px-4 py-2 rounded-lg bg-slate-800 border border-slate-700 text-slate-300 text-xs font-semibold">
                              <span className="material-symbols-outlined text-sm text-emerald-400">task_alt</span>
                              Exam Completed
                            </span>
                          ) : (
                            <button
                              onClick={handleShareExam}
                              disabled={sharingExam || activeExam.selected_count === 0}
                              className="px-4 py-2 rounded-lg bg-emerald-600 hover:bg-emerald-500 disabled:opacity-50 text-xs font-semibold text-white"
                            >
                              {sharingExam ? 'Sharing...' : `3. Approve & Share (${activeExam.selected_count})`}
                            </button>
                          )}
                        </div>
                      </div>
                    </div>

                    {/* 4. Automated Student Review Assignment */}
                    <div className="pt-5 border-t border-slate-800 space-y-4">
                      <div className="flex flex-wrap items-center justify-between gap-2">
                        <div>
                          <h4 className="text-xs font-semibold uppercase tracking-wider text-slate-400">
                            4. Automated Student Review Assignment
                          </h4>
                          <p className="text-xs text-slate-500 mt-0.5">
                            Paste student names (comma or newline separated) to evenly distribute them across assigned coordinators.
                          </p>
                        </div>
                        <span className="text-xs text-slate-400">
                          Assigned: <strong className="text-white">{examReviews.length}</strong>
                        </span>
                      </div>

                      <form onSubmit={handleAssignStudents} className="space-y-2.5">
                        <textarea
                          rows={2}
                          value={studentNamesInput}
                          onChange={(e) => setStudentNamesInput(e.target.value)}
                          placeholder="e.g. Arjun Nair, Meera Menon, Rahul Das"
                          className="w-full px-3.5 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white placeholder-slate-500 focus:outline-none focus:border-indigo-500"
                        />
                        <div className="flex justify-end">
                          <button
                            type="submit"
                            disabled={assigningStudents || !studentNamesInput.trim()}
                            className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-xs font-semibold text-white transition-colors"
                          >
                            {assigningStudents ? 'Assigning...' : 'Auto-Assign Students'}
                          </button>
                        </div>
                      </form>

                      {examReviews.length > 0 && (() => {
                        const rq = reviewSearch.trim().toLowerCase();
                        const filteredReviews = !rq
                          ? examReviews
                          : examReviews.filter(
                              (rev) =>
                                rev.student_name.toLowerCase().includes(rq) ||
                                (rev.coordinator_name || '').toLowerCase().includes(rq) ||
                                rev.status.toLowerCase().includes(rq)
                            );
                        return (
                        <div className="space-y-3">
                          <div className="flex flex-wrap items-center justify-between gap-2">
                            <input
                              type="text"
                              placeholder="Search by student or coordinator name..."
                              value={reviewSearch}
                              onChange={(e) => {
                                setReviewSearch(e.target.value);
                                setExamReviewsPage(1);
                              }}
                              className="w-full sm:w-72 px-3 py-1.5 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white placeholder-slate-500"
                            />
                            <span className="text-xs text-slate-400">
                              Showing <strong className="text-white">{filteredReviews.length}</strong> of{' '}
                              <strong className="text-white">{examReviews.length}</strong>
                            </span>
                          </div>
                          <div className="overflow-x-auto border border-slate-800 rounded-xl">
                            <table className="w-full text-left border-collapse">
                              <thead>
                                <tr className="border-b border-slate-800 text-[11px] uppercase tracking-wider text-slate-400 bg-[#0a0c12]">
                                  <th className="py-2.5 px-3">Student</th>
                                  <th className="py-2.5 px-3">Coordinator</th>
                                  <th className="py-2.5 px-3">Google Meet Link</th>
                                  <th className="py-2.5 px-3">Scores (T / P)</th>
                                  <th className="py-2.5 px-3">Status</th>
                                  <th className="py-2.5 px-3 text-right">Feedback</th>
                                </tr>
                              </thead>
                              <tbody className="divide-y divide-slate-800/80 text-xs">
                                {filteredReviews.length === 0 ? (
                                  <tr>
                                    <td colSpan={6} className="py-6 text-center text-slate-500">
                                      No matching student or coordinator found.
                                    </td>
                                  </tr>
                                ) : (
                                  filteredReviews
                                    .slice(
                                      (examReviewsPage - 1) * EXAM_REVIEWS_PAGE_SIZE,
                                      examReviewsPage * EXAM_REVIEWS_PAGE_SIZE
                                    )
                                    .map((rev) => (
                                <tr key={rev.id} className="hover:bg-white/[0.02]">
                                  <td className="py-2.5 px-3 font-medium text-white">{rev.student_name}</td>
                                  <td className="py-2.5 px-3 text-slate-300">{rev.coordinator_name || '—'}</td>
                                  <td className="py-2.5 px-3">
                                    {rev.meet_link ? (
                                      <div className="flex items-center gap-1.5">
                                        <a
                                          href={rev.meet_link}
                                          target="_blank"
                                          rel="noopener noreferrer"
                                          className="text-indigo-400 hover:underline truncate max-w-[160px]"
                                        >
                                          {rev.meet_link}
                                        </a>
                                        <button
                                          type="button"
                                          title="Copy Meet Link"
                                          onClick={() => {
                                            navigator.clipboard.writeText(rev.meet_link!);
                                            onToast('Meet link copied!', 'success');
                                          }}
                                          className="text-slate-400 hover:text-white p-0.5 rounded"
                                        >
                                          <span className="material-symbols-outlined text-[15px]">content_copy</span>
                                        </button>
                                      </div>
                                    ) : (
                                      <span className="text-slate-500">Pending link</span>
                                    )}
                                  </td>
                                  <td className="py-2.5 px-3 text-slate-300">
                                    {rev.status === 'COMPLETED' ? (
                                      <span>
                                        {rev.theory_score ?? 0} / {rev.practical_score ?? 0}{' '}
                                        {rev.result && rev.result !== 'PENDING' && (
                                          <span
                                            className={`ml-1 px-1.5 py-0.5 rounded text-[10px] font-semibold ${
                                              rev.result === 'PASS'
                                                ? 'bg-emerald-500/15 text-emerald-400'
                                                : 'bg-rose-500/15 text-rose-400'
                                            }`}
                                          >
                                            {rev.result}
                                          </span>
                                        )}
                                      </span>
                                    ) : (
                                      <span className="text-slate-500">—</span>
                                    )}
                                  </td>
                                  <td className="py-2.5 px-3">
                                    <span
                                      className={`px-2 py-0.5 rounded-full text-[10px] font-semibold border ${
                                        rev.status === 'COMPLETED'
                                          ? 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
                                          : rev.meet_link
                                          ? 'bg-indigo-500/15 text-indigo-300 border-indigo-500/30'
                                          : 'bg-amber-500/15 text-amber-400 border-amber-500/30'
                                      }`}
                                    >
                                      {rev.status === 'COMPLETED'
                                        ? 'COMPLETED'
                                        : rev.meet_link
                                        ? 'MEET READY'
                                        : 'PENDING'}
                                    </span>
                                  </td>
                                  <td className="py-2.5 px-3 text-right whitespace-nowrap space-x-1.5">
                                    <button
                                      type="button"
                                      onClick={() => openEditReviewModal(rev)}
                                      className="px-2.5 py-1 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/30 text-[11px] font-semibold text-indigo-300"
                                    >
                                      Edit / Reassign
                                    </button>
                                    <button
                                      type="button"
                                      onClick={() => setReviewDetailTarget(rev)}
                                      className="px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-[11px] font-semibold text-slate-200"
                                    >
                                      View
                                    </button>
                                  </td>
                                </tr>
                                )))}
                              </tbody>
                            </table>
                          </div>
                          {renderPaginationBar(
                            examReviewsPage,
                            filteredReviews.length,
                            EXAM_REVIEWS_PAGE_SIZE,
                            setExamReviewsPage,
                            'students'
                          )}
                        </div>
                        );
                      })()}
                    </div>
                  </div>
                )}
              </div>
            </div>
          </div>
        )}

        {tab === 'all_exams' && (
          <div className="space-y-6">
            <div>
              <h1 className="font-display text-2xl font-bold text-white tracking-tight">All Exams</h1>
              <p className="text-sm text-slate-400 mt-1">
                Filter all scheduled and completed exams. Click any exam to view the coordinators who took it.
              </p>
            </div>

            <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5">
              <div className="flex flex-wrap items-center justify-between gap-3 mb-4">
                <div className="flex items-center gap-2">
                  <label className="text-xs text-slate-400 font-medium">Status:</label>
                  <div className="relative">
                    <select
                      value={examStatusFilter}
                      onChange={(e) => setExamStatusFilter(e.target.value as ExamFilterStatus)}
                      className="appearance-none bg-none pl-3.5 pr-9 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 cursor-pointer"
                    >
                      <option value="ALL">All Statuses</option>
                      <option value="UPCOMING">Upcoming</option>
                      <option value="PENDING">Pending</option>
                      <option value="COMPLETED">Completed</option>
                    </select>
                    <span className="material-symbols-outlined pointer-events-none absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 text-[18px]">
                      expand_more
                    </span>
                  </div>
                </div>
                <input
                  type="text"
                  placeholder="Search batch, type, or exam name..."
                  value={examSearch}
                  onChange={(e) => setExamSearch(e.target.value)}
                  className="w-full sm:w-72 px-3.5 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>

              <div className="overflow-x-auto rounded-xl border border-slate-800">
                <table className="w-full text-left border-collapse">
                  <thead className="bg-[#121622] text-[11px] uppercase tracking-wider text-slate-400">
                    <tr>
                      <th className="py-3 px-4">Exam Name</th>
                      <th className="py-3 px-4">Batch</th>
                      <th className="py-3 px-4">Type</th>
                      <th className="py-3 px-4">Date</th>
                      <th className="py-3 px-4">Coordinators</th>
                      <th className="py-3 px-4">Status</th>
                      <th className="py-3 px-4 text-right">Action</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filteredAllExams.length === 0 ? (
                      <tr>
                        <td colSpan={7} className="py-10 text-center text-slate-500 text-sm">
                          No exams match the selected filter.
                        </td>
                      </tr>
                    ) : (
                      filteredAllExams.map((ex) => (
                        <tr
                          key={ex.id}
                          onClick={() => openExamDetailModal(ex)}
                          className="border-b border-slate-800/70 hover:bg-[#121622] cursor-pointer text-sm transition-colors"
                        >
                          <td className="py-3 px-4 font-medium text-white">{ex.sheet_name}</td>
                          <td className="py-3 px-4">
                            <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 text-xs">
                              {ex.batch_name}
                            </span>
                          </td>
                          <td className="py-3 px-4 text-slate-300 text-xs">{ex.exam_type}</td>
                          <td className="py-3 px-4 text-slate-400 whitespace-nowrap text-xs">{ex.exam_date}</td>
                          <td className="py-3 px-4 text-slate-300 text-xs">
                            <strong>{ex.selected_count}</strong> / {ex.target_count}
                          </td>
                          <td className="py-3 px-4">
                            {(() => {
                              const st = getExamLifecycleStatus(ex);
                              if (st === 'COMPLETED') {
                                return (
                                  <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
                                    Completed
                                  </span>
                                );
                              }
                              if (st === 'PENDING') {
                                return (
                                  <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-amber-500/15 text-amber-300 border border-amber-500/30">
                                    Pending
                                  </span>
                                );
                              }
                              return (
                                <span className="inline-flex items-center px-2.5 py-0.5 rounded-full text-[11px] font-semibold bg-indigo-500/15 text-indigo-300 border border-indigo-500/30">
                                  Upcoming
                                </span>
                              );
                            })()}
                          </td>
                          <td className="py-3 px-4 text-right whitespace-nowrap">
                            <button
                              type="button"
                              onClick={(e) => {
                                e.stopPropagation();
                                openExamDetailModal(ex);
                              }}
                              className="px-3 py-1 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/30 text-indigo-300 text-xs font-semibold"
                            >
                              View Exam
                            </button>
                          </td>
                        </tr>
                      ))
                    )}
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        )}

        {tab === 'question_sets' && (
          <div className="space-y-6">
            <div className="flex flex-wrap items-center justify-between gap-3">
              <div>
                <h1 className="font-display text-2xl font-bold text-white">Question Sets</h1>
                <p className="text-sm text-slate-400">
                  Manage review question sets. Sets are shuffled and automatically assigned to exam coordinators.
                </p>
              </div>
              <button
                type="button"
                onClick={openCreateQuestionSet}
                className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-xs font-semibold text-white inline-flex items-center gap-1.5"
              >
                <span className="material-symbols-outlined text-base">add</span>
                Add New Set
              </button>
            </div>

            {questionSets.length === 0 ? (
              <div className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-10 text-center text-sm text-slate-500">
                No question sets found. Click &ldquo;Add New Set&rdquo; to create one.
              </div>
            ) : (
              <div className="grid grid-cols-1 lg:grid-cols-2 gap-5">
                {questionSets.map((qs) => (
                  <div
                    key={qs.id}
                    className="rounded-2xl bg-[#0d1017] border border-slate-800/80 p-5 flex flex-col justify-between gap-4"
                  >
                    <div className="space-y-3">
                      <div className="flex items-center justify-between gap-2 pb-3 border-b border-slate-800/70">
                        <div className="flex items-center gap-2">
                          <span className="px-2.5 py-0.5 rounded-full text-xs font-semibold bg-indigo-500/15 text-indigo-300 border border-indigo-500/30">
                            {qs.name}
                          </span>
                          <span className="text-xs text-slate-400">{qs.questions.length} question(s)</span>
                        </div>
                        <div className="flex items-center gap-1.5">
                          <button
                            type="button"
                            onClick={() => openEditQuestionSet(qs)}
                            className="px-2.5 py-1 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs font-semibold text-slate-200"
                          >
                            Edit
                          </button>
                          <button
                            type="button"
                            onClick={() => handleDeleteQuestionSet(qs.id, qs.name)}
                            className="px-2.5 py-1 rounded-lg bg-rose-500/10 hover:bg-rose-500/20 border border-rose-500/20 text-xs font-semibold text-rose-300"
                          >
                            Delete
                          </button>
                        </div>
                      </div>
                      <ol className="space-y-2 text-xs text-slate-300 list-decimal list-inside">
                        {qs.questions.map((q, idx) => (
                          <li key={idx} className="leading-relaxed">
                            {q}
                          </li>
                        ))}
                      </ol>
                    </div>
                  </div>
                ))}
              </div>
            )}

            {qsTotalPages > 1 && (
              <div className="flex flex-wrap items-center justify-between gap-3 pt-2 border-t border-slate-800/80">
                <div className="text-xs text-slate-400">
                  Showing{' '}
                  <strong className="text-white">{(qsPage - 1) * QS_PAGE_SIZE + 1}</strong>–
                  <strong className="text-white">{Math.min(qsPage * QS_PAGE_SIZE, qsTotal)}</strong> of{' '}
                  <strong className="text-white">{qsTotal}</strong> sets
                </div>
                <div className="flex items-center gap-1.5">
                  <button
                    type="button"
                    disabled={qsPage <= 1}
                    onClick={() => loadQuestionSets(qsPage - 1)}
                    className="px-3 py-1.5 rounded-lg bg-[#121622] border border-slate-800 hover:border-slate-700 disabled:opacity-40 text-xs font-semibold text-slate-200"
                  >
                    Previous
                  </button>
                  {Array.from({ length: qsTotalPages }, (_, i) => i + 1).map((p) => (
                    <button
                      key={p}
                      type="button"
                      onClick={() => loadQuestionSets(p)}
                      className={`w-8 h-8 rounded-lg text-xs font-semibold border transition-colors ${
                        p === qsPage
                          ? 'bg-indigo-600 border-indigo-500 text-white'
                          : 'bg-[#121622] border-slate-800 text-slate-300 hover:border-slate-700'
                      }`}
                    >
                      {p}
                    </button>
                  ))}
                  <button
                    type="button"
                    disabled={qsPage >= qsTotalPages}
                    onClick={() => loadQuestionSets(qsPage + 1)}
                    className="px-3 py-1.5 rounded-lg bg-[#121622] border border-slate-800 hover:border-slate-700 disabled:opacity-40 text-xs font-semibold text-slate-200"
                  >
                    Next
                  </button>
                </div>
              </div>
            )}
          </div>
        )}
      </main>

      {/* Admin Edit / Reassign Student Review Modal */}
      {editReviewTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => !savingEditReview && setEditReviewTarget(null)}
        >
          <form
            onSubmit={handleSaveAdminReview}
            className="w-full max-w-2xl max-h-[90vh] overflow-y-auto rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-start justify-between gap-3 pb-3 border-b border-slate-800">
              <div>
                <div className="text-[11px] font-semibold uppercase tracking-wider text-indigo-400">
                  Admin Review Control
                </div>
                <h3 className="text-base font-bold text-white mt-0.5">
                  Edit / Reassign: {editReviewTarget.student_name}
                </h3>
              </div>
              <button
                type="button"
                disabled={savingEditReview}
                onClick={() => setEditReviewTarget(null)}
                className="text-slate-400 hover:text-white text-sm"
              >
                ✕
              </button>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Student Name</label>
                <input
                  type="text"
                  required
                  value={editRevStudentName}
                  onChange={(e) => setEditRevStudentName(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Assigned Coordinator (Reassign)</label>
                <select
                  required
                  value={editRevCoordId}
                  onChange={(e) => setEditRevCoordId(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                >
                  {approvedCoordinators.map((c) => (
                    <option key={c.id} value={c.id}>
                      {c.name} ({c.batch_name || 'No Batch'})
                    </option>
                  ))}
                </select>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Google Meet Link</label>
                <input
                  type="url"
                  value={editRevMeetLink}
                  onChange={(e) => setEditRevMeetLink(e.target.value)}
                  placeholder="https://meet.google.com/..."
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Meeting Recording Link</label>
                <input
                  type="url"
                  value={editRevRecording}
                  onChange={(e) => setEditRevRecording(e.target.value)}
                  placeholder="https://drive.google.com/..."
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
            </div>

            <div className="grid grid-cols-2 sm:grid-cols-4 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Theory Score</label>
                <input
                  type="number"
                  min={0}
                  value={editRevTheory}
                  onChange={(e) => setEditRevTheory(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Practical Score</label>
                <input
                  type="number"
                  min={0}
                  value={editRevPractical}
                  onChange={(e) => setEditRevPractical(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Result</label>
                <select
                  value={editRevResult}
                  onChange={(e) => setEditRevResult(e.target.value as 'PENDING' | 'PASS' | 'FAIL')}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                >
                  <option value="PENDING">PENDING</option>
                  <option value="PASS">PASS</option>
                  <option value="FAIL">FAIL</option>
                </select>
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Status</label>
                <select
                  value={editRevStatus}
                  onChange={(e) => setEditRevStatus(e.target.value as 'PENDING' | 'COMPLETED')}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                >
                  <option value="PENDING">PENDING</option>
                  <option value="COMPLETED">COMPLETED</option>
                </select>
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Practical Start Time</label>
                <input
                  type="time"
                  value={editRevStartTime}
                  onChange={(e) => setEditRevStartTime(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Practical End Time</label>
                <input
                  type="time"
                  value={editRevEndTime}
                  onChange={(e) => setEditRevEndTime(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Questions Asked</label>
              <textarea
                rows={2}
                value={editRevQuestions}
                onChange={(e) => setEditRevQuestions(e.target.value)}
                className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
              />
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Coordinator Feedback</label>
              <textarea
                rows={2}
                value={editRevFeedback}
                onChange={(e) => setEditRevFeedback(e.target.value)}
                className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
              />
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
              <button
                type="button"
                disabled={savingEditReview}
                onClick={() => handleDeleteAdminReview(editReviewTarget.id, editReviewTarget.student_name)}
                className="px-3.5 py-2 rounded-lg bg-rose-600/20 hover:bg-rose-600/30 border border-rose-500/30 text-xs font-semibold text-rose-300"
              >
                Delete Student
              </button>
              <div className="flex items-center gap-2">
                <button
                  type="button"
                  disabled={savingEditReview}
                  onClick={() => setEditReviewTarget(null)}
                  className="px-4 py-2 rounded-lg border border-slate-700 hover:bg-slate-800 text-xs font-semibold text-slate-300"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={savingEditReview}
                  className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-xs font-semibold text-white"
                >
                  {savingEditReview ? 'Saving...' : 'Save Changes'}
                </button>
              </div>
            </div>
          </form>
        </div>
      )}

      {/* Create New Exam Modal */}
      {createExamModalOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => !creatingExam && setCreateExamModalOpen(false)}
        >
          <form
            onSubmit={handleCreateExam}
            className="w-full max-w-md rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <div>
                <h3 className="text-base font-bold text-white">Create New Exam</h3>
                <p className="text-xs text-slate-400 mt-0.5">
                  Schedule a new Foundation exam and notify eligible coordinators.
                </p>
              </div>
              <button
                type="button"
                disabled={creatingExam}
                onClick={() => setCreateExamModalOpen(false)}
                className="text-slate-400 hover:text-white text-sm"
              >
                ✕
              </button>
            </div>

            <div className="relative">
              <label className="block text-xs text-slate-300 mb-1">Batch Name</label>
              <div className="relative">
                <input
                  type="text"
                  required
                  pattern="[A-Z0-9]+"
                  title="Uppercase letters and numbers only, no spaces"
                  value={batchInput}
                  onFocus={() => setBatchDropdownOpen(true)}
                  onBlur={() => setTimeout(() => setBatchDropdownOpen(false), 150)}
                  onChange={(e) => {
                    const formatted = e.target.value.toUpperCase().replace(/[^A-Z0-9]/g, '');
                    setBatchInput(formatted);
                    setBatchDropdownOpen(true);
                  }}
                  placeholder="Select or type batch (e.g. FP138)"
                  className="w-full pl-3.5 pr-9 py-2 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white focus:outline-none focus:border-indigo-500 uppercase"
                />
                <button
                  type="button"
                  tabIndex={-1}
                  onMouseDown={(e) => {
                    e.preventDefault();
                    setBatchDropdownOpen((prev) => !prev);
                  }}
                  className="absolute right-2 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white p-0.5"
                >
                  <span className="material-symbols-outlined text-[18px]">
                    {batchDropdownOpen ? 'expand_less' : 'expand_more'}
                  </span>
                </button>
              </div>
              {batchDropdownOpen && (
                <div className="absolute z-20 left-0 right-0 mt-1 max-h-48 overflow-y-auto rounded-lg bg-[#121622] border border-slate-700 shadow-xl py-1">
                  {batches
                    .filter(
                      (b) =>
                        !batchInput.trim() ||
                        b.batch_name.toLowerCase().includes(batchInput.trim().toLowerCase())
                    )
                    .map((b) => (
                      <button
                        key={b.id}
                        type="button"
                        onMouseDown={(e) => {
                          e.preventDefault();
                          setBatchInput(b.batch_name);
                          setBatchDropdownOpen(false);
                        }}
                        className={`w-full text-left px-3.5 py-2 text-xs transition-colors flex items-center justify-between ${
                          batchInput.toUpperCase() === b.batch_name.toUpperCase()
                            ? 'bg-indigo-600/20 text-indigo-300 font-semibold'
                            : 'text-slate-200 hover:bg-slate-800'
                        }`}
                      >
                        <span>{b.batch_name}</span>
                      </button>
                    ))}
                  {batchInput.trim() &&
                    !batches.some(
                      (b) => b.batch_name.toLowerCase() === batchInput.trim().toLowerCase()
                    ) && (
                      <button
                        type="button"
                        onMouseDown={(e) => {
                          e.preventDefault();
                          setBatchDropdownOpen(false);
                        }}
                        className="w-full text-left px-3.5 py-2 text-[11px] text-slate-400 hover:bg-slate-800 border-t border-slate-800"
                      >
                        Use custom batch: <strong className="text-white">{batchInput.trim()}</strong>
                      </button>
                    )}
                </div>
              )}
            </div>

            <div>
              <label className="block text-xs text-slate-300 mb-1">Exam Type</label>
              <select
                value={typeInput}
                onChange={(e) => setTypeInput(e.target.value as any)}
                className="w-full px-3.5 py-2 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
              >
                <option value="Main">Foundation Main</option>
                <option value="Mock">Foundation Mock</option>
                <option value="Reattempt">Foundation Reattempt</option>
              </select>
            </div>

            <div className="grid grid-cols-2 gap-3">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Exam Date</label>
                <input
                  type="date"
                  required
                  value={dateInput}
                  onChange={(e) => setDateInput(e.target.value)}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
              <div>
                <label className="block text-xs text-slate-300 mb-1">Need Coords</label>
                <input
                  type="number"
                  min={1}
                  required
                  value={targetCountInput}
                  onChange={(e) => setTargetCountInput(e.target.value)}
                  onBlur={() => {
                    if (!targetCountInput || parseInt(targetCountInput, 10) < 1) {
                      setTargetCountInput('1');
                    }
                  }}
                  className="w-full px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white"
                />
              </div>
            </div>

            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                disabled={creatingExam}
                onClick={() => setCreateExamModalOpen(false)}
                className="px-4 py-2 rounded-lg border border-slate-700 hover:bg-slate-800 text-xs font-semibold text-slate-300"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={creatingExam}
                className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-xs font-semibold text-white"
              >
                {creatingExam ? 'Creating...' : '+ Create Exam'}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Question Set Create/Edit Modal */}
      {qsModalOpen && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => !savingQs && setQsModalOpen(false)}
        >
          <div
            className="w-full max-w-2xl max-h-[90vh] overflow-y-auto rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between">
              <h3 className="text-base font-bold text-white">
                {qsEditingId ? 'Edit Question Set' : 'Add New Question Set'}
              </h3>
              <button
                type="button"
                disabled={savingQs}
                onClick={() => setQsModalOpen(false)}
                className="text-slate-400 hover:text-white text-sm"
              >
                ✕
              </button>
            </div>

            <form onSubmit={handleSaveQuestionSet} className="space-y-4">
              <div>
                <label className="block text-xs text-slate-300 mb-1">Set Name</label>
                <input
                  type="text"
                  required
                  value={qsNameInput}
                  onChange={(e) => setQsNameInput(e.target.value)}
                  placeholder="e.g. Set 15"
                  className="w-full px-3.5 py-2 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white focus:outline-none focus:border-indigo-500"
                />
              </div>

              <div className="space-y-2.5">
                <div className="flex items-center justify-between">
                  <label className="block text-xs text-slate-300">Questions</label>
                  <button
                    type="button"
                    onClick={() => setQsQuestionsInput((prev) => [...prev, ''])}
                    className="px-2.5 py-1 rounded-lg bg-indigo-600/20 hover:bg-indigo-600/30 border border-indigo-500/30 text-indigo-300 text-xs font-semibold"
                  >
                    + Add Question
                  </button>
                </div>

                {qsQuestionsInput.map((q, idx) => (
                  <div key={idx} className="flex items-start gap-2">
                    <span className="text-xs text-slate-500 pt-2.5 w-5 text-right shrink-0">{idx + 1}.</span>
                    <textarea
                      rows={2}
                      value={q}
                      onChange={(e) => {
                        const val = e.target.value;
                        setQsQuestionsInput((prev) => prev.map((item, i) => (i === idx ? val : item)));
                      }}
                      placeholder={`Enter question #${idx + 1}...`}
                      className="flex-1 px-3 py-2 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white focus:outline-none focus:border-indigo-500"
                    />
                    {qsQuestionsInput.length > 1 && (
                      <button
                        type="button"
                        title="Remove Question"
                        onClick={() => setQsQuestionsInput((prev) => prev.filter((_, i) => i !== idx))}
                        className="p-2 rounded-lg text-slate-400 hover:text-rose-400 hover:bg-rose-500/10"
                      >
                        <span className="material-symbols-outlined text-[16px]">delete</span>
                      </button>
                    )}
                  </div>
                ))}
              </div>

              <div className="flex justify-end gap-2 pt-2">
                <button
                  type="button"
                  disabled={savingQs}
                  onClick={() => setQsModalOpen(false)}
                  className="px-4 py-2 rounded-lg border border-slate-700 hover:bg-slate-800 text-xs font-semibold text-slate-300"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={savingQs}
                  className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-xs font-semibold text-white"
                >
                  {savingQs ? 'Saving...' : qsEditingId ? 'Save Changes' : 'Create Set'}
                </button>
              </div>
            </form>
          </div>
        </div>
      )}

      {/* Exam Coordinators Detail Modal */}
      {examDetailTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setExamDetailTarget(null)}
        >
          <div
            className="w-full max-w-2xl rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex flex-wrap items-start justify-between gap-3 mb-4 pb-4 border-b border-slate-800">
              <div>
                <div className="text-[11px] font-semibold uppercase tracking-wider text-indigo-400">
                  Exam Overview
                </div>
                <h3 className="font-display text-lg font-bold text-white mt-0.5">{examDetailTarget.sheet_name}</h3>
              </div>
              <div className="flex items-center gap-2">
                {examBadge(examDetailTarget.status)}
                {examDetailTarget.spreadsheet_url && (
                  <a
                    href={examDetailTarget.spreadsheet_url}
                    target="_blank"
                    rel="noreferrer"
                    className="px-3 py-1.5 rounded-lg bg-emerald-600 hover:bg-emerald-500 text-xs font-semibold text-white"
                  >
                    Open Sheet &#8599;
                  </a>
                )}
              </div>
            </div>

            <div className="grid grid-cols-1 sm:grid-cols-3 gap-3 mb-5">
              <div className="rounded-xl bg-[#121622] border border-slate-800 p-3.5">
                <div className="text-[11px] text-slate-400 uppercase font-semibold">Exam Date</div>
                <div className="text-sm font-bold text-white mt-1">{examDetailTarget.exam_date}</div>
              </div>
              <div className="rounded-xl bg-[#121622] border border-slate-800 p-3.5">
                <div className="text-[11px] text-slate-400 uppercase font-semibold">Batch &amp; Type</div>
                <div className="text-sm font-bold text-white mt-1">
                  {examDetailTarget.batch_name} &bull; Foundation {examDetailTarget.exam_type}
                </div>
              </div>
              <div className="rounded-xl bg-[#121622] border border-slate-800 p-3.5">
                <div className="text-[11px] text-slate-400 uppercase font-semibold">Total Coordinators</div>
                <div className="text-sm font-bold text-indigo-300 mt-1">
                  {loadingExamDetail ? '...' : `${examDetailCoords.length} / ${examDetailTarget.target_count}`}
                </div>
              </div>
            </div>

            <div className="flex flex-wrap items-center justify-between gap-2 mb-3">
              <div className="text-xs font-bold uppercase tracking-wider text-slate-400">
                List of Coordinators ({examDetailCoords.length})
              </div>
              <div className="flex flex-wrap items-center gap-2">
                <input
                  type="text"
                  placeholder="Search coordinator, batch, set..."
                  value={examDetailSearch}
                  onChange={(e) => setExamDetailSearch(e.target.value)}
                  className="px-2.5 py-1.5 rounded-lg bg-[#121622] border border-slate-800 text-xs text-white w-48"
                />
                <select
                  value={examDetailStatus}
                  onChange={(e) => setExamDetailStatus(e.target.value as any)}
                  className="px-2.5 py-1.5 rounded-lg bg-[#121622] border border-slate-800 text-xs text-slate-200"
                >
                  <option value="ALL">All Statuses</option>
                  <option value="SHARED">Shared</option>
                  <option value="INTERESTED">Interested</option>
                  <option value="SELECTED">Selected</option>
                </select>
                <select
                  value={examDetailSort}
                  onChange={(e) => setExamDetailSort(e.target.value as any)}
                  className="px-2.5 py-1.5 rounded-lg bg-[#121622] border border-slate-800 text-xs text-slate-200"
                >
                  <option value="SLOT">Sort: Slot Order</option>
                  <option value="MOST_EXAMS">Sort: Most Exams Taken</option>
                  <option value="LEAST_EXAMS">Sort: Least Exams Taken</option>
                </select>
              </div>
            </div>

            {loadingExamDetail ? (
              <div className="py-10 text-center text-slate-400 text-sm">Loading coordinators...</div>
            ) : (() => {
              const q = examDetailSearch.trim().toLowerCase();
              const filtered = examDetailCoords
                .filter((ec) => {
                  if (examDetailStatus === 'SHARED' && !ec.access_granted) return false;
                  if (examDetailStatus === 'INTERESTED' && (ec.access_granted || ec.rsvp_status !== 'INTERESTED')) return false;
                  if (examDetailStatus === 'SELECTED' && (ec.access_granted || ec.rsvp_status !== 'SELECTED')) return false;
                  if (!q) return true;
                  return (
                    ec.name.toLowerCase().includes(q) ||
                    ec.email.toLowerCase().includes(q) ||
                    (ec.batch_name || '').toLowerCase().includes(q) ||
                    (ec.question_set_name || '').toLowerCase().includes(q)
                  );
                })
                .sort((a, b) => {
                  if (examDetailSort === 'MOST_EXAMS') return (b.exams_taken ?? 0) - (a.exams_taken ?? 0);
                  if (examDetailSort === 'LEAST_EXAMS') return (a.exams_taken ?? 0) - (b.exams_taken ?? 0);
                  return 0;
                });

              if (filtered.length === 0) {
                return (
                  <div className="py-10 text-center text-slate-500 text-sm rounded-xl border border-slate-800 bg-[#121622]/40">
                    {examDetailCoords.length === 0
                      ? 'No coordinators assigned to this exam yet.'
                      : 'No coordinators match the current filters.'}
                  </div>
                );
              }

              return (
              <div className="max-h-72 overflow-y-auto rounded-xl border border-slate-800">
                <table className="w-full text-left border-collapse">
                  <thead className="bg-[#121622] text-[11px] uppercase tracking-wider text-slate-400 sticky top-0">
                    <tr>
                      <th className="py-2.5 px-3">Slot</th>
                      <th className="py-2.5 px-3">Coordinator</th>
                      <th className="py-2.5 px-3">Batch</th>
                      <th className="py-2.5 px-3">Question Set</th>
                      <th className="py-2.5 px-3 text-right">Students</th>
                      <th className="py-2.5 px-3 text-right">Exams Taken</th>
                      <th className="py-2.5 px-3 text-right">Sheet Access</th>
                    </tr>
                  </thead>
                  <tbody>
                    {filtered.map((ec, idx) => (
                      <tr key={ec.id} className="border-b border-slate-800/60 last:border-0 text-sm">
                        <td className="py-2.5 px-3 text-xs text-slate-400">
                          #{ec.slot_order > 0 ? ec.slot_order : idx + 1}
                        </td>
                        <td className="py-2.5 px-3">
                          <div className="font-medium text-white">{ec.name}</div>
                          <div className="text-xs text-slate-400">{ec.email}</div>
                        </td>
                        <td className="py-2.5 px-3">
                          <span className="px-2 py-0.5 rounded bg-slate-800 text-slate-300 text-xs">
                            {ec.batch_name || '—'}
                          </span>
                        </td>
                        <td className="py-2.5 px-3 text-xs">
                          {ec.question_set_name ? (
                            <span className="px-2 py-0.5 rounded bg-indigo-500/15 text-indigo-300 border border-indigo-500/30 font-semibold">
                              {ec.question_set_name}
                            </span>
                          ) : (
                            <span className="text-slate-500">—</span>
                          )}
                        </td>
                        <td className="py-2.5 px-3 text-right text-xs text-slate-300">
                          <strong className="text-emerald-400">{ec.students_completed ?? 0}</strong> /{' '}
                          {ec.students_assigned ?? 0}
                        </td>
                        <td className="py-2.5 px-3 text-right">
                          <span className="px-2 py-0.5 rounded-full bg-slate-800 text-slate-200 text-xs font-semibold">
                            {ec.exams_taken ?? 0}
                          </span>
                        </td>
                        <td className="py-2.5 px-3 text-right">
                          {ec.access_granted ? (
                            <span className="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30">
                              Shared
                            </span>
                          ) : (
                            <span className="px-2 py-0.5 rounded-full text-[11px] font-semibold bg-indigo-500/15 text-indigo-300 border border-indigo-500/30">
                              {ec.rsvp_status}
                            </span>
                          )}
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
              </div>
              );
            })()}

            <div className="mt-5 flex justify-end">
              <button
                onClick={() => setExamDetailTarget(null)}
                className="px-4 py-2 rounded-lg border border-slate-700 hover:bg-slate-800 text-xs font-semibold text-slate-300"
              >
                Close
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Student Review Feedback Modal */}
      {reviewDetailTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setReviewDetailTarget(null)}
        >
          <div
            className="w-full max-w-lg rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-start justify-between gap-3">
              <div>
                <h3 className="text-base font-bold text-white">{reviewDetailTarget.student_name}</h3>
                <p className="text-xs text-slate-400 mt-0.5">
                  Coordinator: {reviewDetailTarget.coordinator_name || 'Unassigned'}
                </p>
              </div>
              <button
                onClick={() => setReviewDetailTarget(null)}
                className="text-slate-400 hover:text-white text-sm"
              >
                ✕
              </button>
            </div>

            <div className="grid grid-cols-3 gap-2.5 text-xs">
              <div className="rounded-lg bg-[#121622] border border-slate-800 p-3">
                <div className="text-slate-400">Theory</div>
                <div className="text-white font-semibold mt-0.5">{reviewDetailTarget.theory_score ?? '—'}</div>
              </div>
              <div className="rounded-lg bg-[#121622] border border-slate-800 p-3">
                <div className="text-slate-400">Practical</div>
                <div className="text-white font-semibold mt-0.5">{reviewDetailTarget.practical_score ?? '—'}</div>
              </div>
              <div className="rounded-lg bg-[#121622] border border-slate-800 p-3">
                <div className="text-slate-400">Result</div>
                <div className="text-white font-semibold mt-0.5">{reviewDetailTarget.result || 'Pending'}</div>
              </div>
            </div>

            {(reviewDetailTarget.practical_start_time ||
              reviewDetailTarget.practical_end_time ||
              reviewDetailTarget.recording_link) && (
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-2.5 text-xs">
                <div className="rounded-lg bg-[#121622] border border-slate-800 p-3">
                  <div className="text-slate-400">Practical Time</div>
                  <div className="text-white font-semibold mt-0.5">
                    {reviewDetailTarget.practical_start_time || '—'} – {reviewDetailTarget.practical_end_time || '—'}
                  </div>
                </div>
                <div className="rounded-lg bg-[#121622] border border-slate-800 p-3">
                  <div className="text-slate-400">Meeting Recording</div>
                  {reviewDetailTarget.recording_link ? (
                    <a
                      href={reviewDetailTarget.recording_link}
                      target="_blank"
                      rel="noopener noreferrer"
                      className="text-indigo-400 hover:underline font-semibold mt-0.5 block truncate"
                    >
                      {reviewDetailTarget.recording_link}
                    </a>
                  ) : (
                    <div className="text-slate-500 mt-0.5">—</div>
                  )}
                </div>
              </div>
            )}

            <div className="space-y-1.5">
              <div className="text-xs font-semibold text-slate-300">Questions Asked</div>
              <div className="rounded-lg bg-[#121622] border border-slate-800 p-3 text-xs text-slate-300 whitespace-pre-wrap min-h-[56px]">
                {reviewDetailTarget.questions_asked || 'No questions recorded yet.'}
              </div>
            </div>

            <div className="space-y-1.5">
              <div className="text-xs font-semibold text-slate-300">Coordinator Feedback</div>
              <div className="rounded-lg bg-[#121622] border border-slate-800 p-3 text-xs text-slate-300 whitespace-pre-wrap min-h-[56px]">
                {reviewDetailTarget.feedback || 'No feedback submitted yet.'}
              </div>
            </div>

            <div className="flex justify-end pt-1">
              <button
                onClick={() => setReviewDetailTarget(null)}
                className="px-4 py-2 rounded-lg border border-slate-700 hover:bg-slate-800 text-xs font-semibold text-slate-300"
              >
                Close
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Delete Exam Confirmation Modal */}
      {deleteExamTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => !deletingExam && setDeleteExamTarget(null)}
        >
          <div
            className="w-full max-w-md rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl space-y-4"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-start justify-between gap-3">
              <div>
                <h3 className="text-base font-bold text-white">Delete Exam</h3>
                <p className="text-xs text-slate-400 mt-1">
                  Are you sure you want to delete <strong className="text-white">{deleteExamTarget.sheet_name}</strong>? This will also remove its coordinator assignments and student reviews.
                </p>
              </div>
              <button
                type="button"
                disabled={deletingExam}
                onClick={() => setDeleteExamTarget(null)}
                className="text-slate-400 hover:text-white text-sm"
              >
                ✕
              </button>
            </div>
            <div className="flex justify-end gap-2 pt-2">
              <button
                type="button"
                disabled={deletingExam}
                onClick={() => setDeleteExamTarget(null)}
                className="px-4 py-2 rounded-lg border border-slate-700 hover:bg-slate-800 text-xs font-semibold text-slate-300"
              >
                Cancel
              </button>
              <button
                type="button"
                disabled={deletingExam}
                onClick={handleDeleteExam}
                className="px-4 py-2 rounded-lg bg-rose-600 hover:bg-rose-500 disabled:opacity-50 text-xs font-semibold text-white"
              >
                {deletingExam ? 'Deleting...' : 'Delete Exam'}
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Details Modal */}
      {detailTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setDetailTarget(null)}
        >
          <div
            className="w-full max-w-lg rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
          >
            <div className="flex items-center justify-between mb-4">
              <h3 className="font-display text-lg font-bold text-white">Coordinator Details</h3>
              <StatusBadge status={detailTarget.status} />
            </div>
            <div className="space-y-2 text-sm text-slate-300">
              <div>
                <span className="text-slate-500">Name:</span> <strong>{detailTarget.name}</strong>
              </div>
              <div>
                <span className="text-slate-500">Email:</span> {detailTarget.email}
              </div>
              <div>
                <span className="text-slate-500">Phone:</span> {detailTarget.phone}
              </div>
              <div>
                <span className="text-slate-500">Batch:</span> {detailTarget.batch_name || '—'}
              </div>
              <div>
                <span className="text-slate-500">Type:</span> {detailTarget.registration_type}
              </div>
              {detailTarget.on_hold && (
                <div className="p-3 rounded-lg bg-amber-950/40 border border-amber-500/30 text-amber-200 text-xs">
                  <strong>On Hold:</strong> {detailTarget.hold_reason}
                </div>
              )}
              {detailTarget.rejection_reason && (
                <div className="p-3 rounded-lg bg-rose-950/40 border border-rose-500/30 text-rose-200 text-xs">
                  <strong>Rejection Reason:</strong> {detailTarget.rejection_reason}
                </div>
              )}
            </div>
            <div className="mt-6 flex justify-end">
              <button
                onClick={() => setDetailTarget(null)}
                className="px-4 py-2 rounded-lg border border-slate-700 text-xs font-semibold text-slate-300"
              >
                Close
              </button>
            </div>
          </div>
        </div>
      )}

      {/* Reject Modal */}
      {rejectTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setRejectTarget(null)}
        >
          <form
            onSubmit={handleRejectSubmit}
            className="w-full max-w-lg rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
          >
            <h3 className="font-display text-lg font-bold text-white mb-1">Reject Application</h3>
            <p className="text-xs text-slate-400 mb-4">{rejectTarget.name}</p>
            <textarea
              rows={3}
              required
              value={rejectReason}
              onChange={(e) => setRejectReason(e.target.value)}
              placeholder="Enter rejection reason..."
              className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
            />
            <div className="mt-4 flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setRejectTarget(null)}
                className="px-4 py-2 rounded-lg border border-slate-700 text-xs font-semibold text-slate-300"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={submitting}
                className="px-4 py-2 rounded-lg bg-rose-600 hover:bg-rose-500 disabled:opacity-50 text-xs font-semibold text-white"
              >
                {submitting ? 'Rejecting...' : 'Confirm Reject'}
              </button>
            </div>
          </form>
        </div>
      )}

      {/* Hold Modal */}
      {holdTarget && (
        <div
          className="fixed inset-0 z-40 bg-black/70 backdrop-blur-sm flex items-center justify-center p-4"
          onClick={() => setHoldTarget(null)}
        >
          <form
            onSubmit={handleHoldSubmit}
            className="w-full max-w-lg rounded-2xl bg-[#0d1017] border border-slate-800 p-6 shadow-2xl"
            onClick={(e) => e.stopPropagation()}
          >
            <h3 className="font-display text-lg font-bold text-white mb-1">Put Coordinator on Hold</h3>
            <p className="text-xs text-slate-400 mb-4">{holdTarget.name}</p>
            <textarea
              rows={3}
              required
              value={holdReason}
              onChange={(e) => setHoldReason(e.target.value)}
              placeholder="Enter hold reason..."
              className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-sm text-white"
            />
            <div className="mt-4 flex justify-end gap-2">
              <button
                type="button"
                onClick={() => setHoldTarget(null)}
                className="px-4 py-2 rounded-lg border border-slate-700 text-xs font-semibold text-slate-300"
              >
                Cancel
              </button>
              <button
                type="submit"
                disabled={submitting}
                className="px-4 py-2 rounded-lg bg-amber-600 hover:bg-amber-500 disabled:opacity-50 text-xs font-semibold text-white"
              >
                {submitting ? 'Saving...' : 'Confirm Hold'}
              </button>
            </div>
          </form>
        </div>
      )}
    </div>
  );
};
