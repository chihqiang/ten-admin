/** 当前用户签到接口。 */
import { client } from "@/lib/client";

/** 今日签到状态。 */
export interface CheckinStatus {
  checkedInToday: boolean;
  currentStreak: number;
  totalDays: number;
  maxStreak: number;
  lastCheckinDate: string;
}

/** 签到结果。 */
export interface CheckinResult {
  checkinDate: string;
  streak: number;
  totalDays: number;
}

/** 一条签到记录。 */
export interface CheckinRecord {
  id: number;
  userId: number;
  username: string;
  checkinDate: string;
  streak: number;
  createdAt: string;
}

/** 签到记录响应。 */
export interface CheckinRecords {
  month: string;
  list: CheckinRecord[];
}

/** 签到接口。 */
export const checkinApi = {
  status() {
    return client.get<CheckinStatus>("/user/checkin/status");
  },
  checkIn() {
    return client.post<CheckinResult>("/user/checkin/check-in");
  },
  records(month: string) {
    return client.get<CheckinRecords>(
      `/user/checkin/records?month=${encodeURIComponent(month)}`,
    );
  },
};
