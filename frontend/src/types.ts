export type UserRole = 'STUDENT_COORDINATOR' | 'ADMIN';
export type ApplicationStatus = 'PENDING' | 'APPROVED' | 'REJECTED';

export interface Batch {
  id: string;
  batch_name: string;
  is_active: boolean;
  created_at: string;
}

export interface UserProfile {
  id: string;
  name: string;
  email: string;
  phone: string;
  batch_id: string | null;
  batch_name: string;
  role: UserRole;
  status: ApplicationStatus;
  is_existing_coordinator: boolean;
  rejection_reason: string;
  reviewed_at?: string;
  created_at: string;
}

export interface CoordinatorSummary {
  id: string;
  application_id: string;
  name: string;
  email: string;
  phone: string;
  batch_id: string | null;
  batch_name: string;
  is_existing_coordinator: boolean;
  registration_type: string;
  status: ApplicationStatus;
  rejection_reason: string;
  on_hold?: boolean;
  hold_reason?: string;
  reviewed_by_name?: string;
  reviewed_at?: string;
  created_at: string;
}

export interface NotificationItem {
  id: string;
  title: string;
  message: string;
  is_read: boolean;
  created_at: string;
}

export interface ActivityLog {
  id: string;
  action: string;
  details: string;
  created_at: string;
}

export interface AdminOverview {
  total_coordinators: number;
  approved: number;
  pending: number;
  rejected: number;
  on_hold: number;
  total_exams: number;
  active_exams: number;
  shared_exams: number;
}

export interface Exam {
  id: string;
  batch_id: string | null;
  batch_name: string;
  exam_type: 'Main' | 'Mock' | 'Reattempt';
  exam_date: string;
  sheet_name: string;
  target_count: number;
  selected_count: number;
  spreadsheet_url: string;
  status: 'OPEN' | 'PUBLISHED' | 'READY_FOR_APPROVAL' | 'FULLY_STAFFED' | 'SHARED' | 'COMPLETED';
  created_at: string;
}

export interface ExamCoordinator {
  id: string;
  exam_id: string;
  user_id: string;
  name: string;
  email: string;
  batch_name: string;
  rsvp_status: string;
  slot_order: number;
  access_granted: boolean;
  granted_at?: string;
  question_set_name?: string;
  exams_taken?: number;
  students_assigned?: number;
  students_completed?: number;
}

export interface CoordinatorExamRequest {
  id: string;
  batch_name: string;
  exam_type: string;
  exam_date: string;
  sheet_name: string;
  target_count: number;
  filled_count: number;
  status: string;
  my_status: string;
  my_slot_order: number;
}

export interface StudentReview {
  id: string;
  exam_id: string;
  exam_name: string;
  exam_date: string;
  coordinator_id: string;
  coordinator_name: string;
  coordinator_email: string;
  student_name: string;
  batch_name: string;
  meet_link: string;
  theory_score: number | null;
  practical_score: number | null;
  practical_start_time: string;
  practical_end_time: string;
  recording_link: string;
  result: 'PENDING' | 'PASS' | 'FAIL';
  questions_asked: string;
  feedback: string;
  status: 'PENDING' | 'COMPLETED';
  evaluated_at?: string;
  created_at: string;
}

export interface QuestionSet {
  id: string;
  name: string;
  questions: string[];
  created_at: string;
  updated_at: string;
}

export interface CoordinatorQuestionSet {
  exam_id: string;
  exam_name: string;
  exam_date: string;
  exam_status: string;
  spreadsheet_url: string;
  question_set_id: string;
  question_set_name: string;
  questions: string[];
}

export interface LiveExamCoordinatorProgress {
  coordinator_id: string;
  coordinator_name: string;
  coordinator_email: string;
  question_set_name: string;
  meet_link: string;
  assigned_students: number;
  completed_students: number;
  pending_students: number;
}

export interface LiveExamProgress {
  exam_id: string;
  sheet_name: string;
  batch_name: string;
  exam_type: string;
  exam_date: string;
  status: string;
  is_today: boolean;
  total_coordinators: number;
  total_students: number;
  completed_students: number;
  pending_students: number;
  meet_ready_students: number;
  coordinators: LiveExamCoordinatorProgress[];
}
