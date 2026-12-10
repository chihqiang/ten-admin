import { CronExpressionParser } from "cron-parser";
import { format } from "date-fns";

/** 计算 cron 表达式未来若干次执行时间。 */
export function nextCronRuns(expression: string, count = 3): Date[] {
  const value = expression.trim();
  if (!value) return [];

  try {
    const interval = CronExpressionParser.parse(value);
    const runs: Date[] = [];
    for (let index = 0; index < Math.min(Math.max(count, 1), 10); index += 1) {
      runs.push(interval.next().toDate());
    }
    return runs;
  } catch {
    return [];
  }
}

/** 格式化 cron 执行时间。 */
export function formatCronRun(date: Date) {
  return format(date, "MM-dd HH:mm");
}
