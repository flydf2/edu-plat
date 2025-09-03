/**
 * 参与者对象
 */
export interface Participant {
  id: number;
  user_id: number;
  role: 'organizer' | 'attendee';
  status: 'accepted' | 'declined' | 'tentative' | 'needs_action';
  response_note?: string;
  created_at: string;
  updated_at: string;
  user_name?: string; // 扩展字段，非API返回
}

/**
 * 附件对象
 */
export interface Attachment {
  id: number;
  file_name: string;
  file_url: string;
  file_size: number;
  file_type: string;
  uploaded_by: number;
  created_at: string;
}

/**
 * 日程对象
 */
export interface Reminder {
  id: number;
  title: string;
  description?: string;
  start_time: string;
  end_time: string;
  all_day: boolean;
  repeat_type: 'none' | 'daily' | 'weekly' | 'monthly' | 'yearly';
  repeat_interval: number;
  repeat_end_date?: string;
  reminder_time?: string;
  reminder_type?: 'push' | 'email' | 'sms';
  status: 'active' | 'completed' | 'cancelled';
  created_by: number;
  location?: string;
  color?: string;
  priority: 'low' | 'medium' | 'high' | 'urgent';
  created_at: string;
  updated_at: string;
  participants?: Participant[];
  attachments?: Attachment[];
}

/**
 * 日程查询参数
 */
export interface ReminderQuery {
  start_time: string;
  end_time: string;
  status?: 'active' | 'completed' | 'cancelled';
  priority?: 'low' | 'medium' | 'high' | 'urgent';
  created_by?: number;
  participant?: number;
  page?: number;
  page_size?: number;
}