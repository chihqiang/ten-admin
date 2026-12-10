"use client";

import { useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Eye, RotateCw } from "lucide-react";

import { listTaskRuns } from "@/api/tasks";
import type { ScheduledTask, TaskRun } from "@/api/tasks";
import { ApiError } from "@/lib/client";
import { DataPagination } from "@/components/common/data-pagination";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDateTime, formatDuration } from "@/lib/format";

interface TaskRunsDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  task: ScheduledTask | null;
}

export function TaskRunsDialog({ open, onOpenChange, task }: TaskRunsDialogProps) {
  const [page, setPage] = useState(1);
  const [size, setSize] = useState(10);
  const [status, setStatus] = useState("");
  const [detailRun, setDetailRun] = useState<TaskRun | null>(null);

  const runsQuery = useQuery({
    queryKey: ["task-runs", task?.id, page, size, status],
    queryFn: () =>
      listTaskRuns(task!.id, {
        page,
        size,
        status: status || undefined,
      }),
    enabled: open && Boolean(task),
    placeholderData: keepPreviousData,
  });

  const errorMessage =
    runsQuery.error instanceof ApiError
      ? runsQuery.error.message
      : "执行记录加载失败，请稍后重试。";

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-4xl">
        <DialogHeader>
          <DialogTitle>执行记录</DialogTitle>
          <DialogDescription>
            任务 <span className="text-foreground font-medium">{task?.name}</span> 的最近执行历史。
          </DialogDescription>
        </DialogHeader>

        <div className="flex items-center justify-between gap-3">
          <Select
            value={status || "all"}
            onValueChange={(value) => {
              setPage(1);
              setStatus(value === "all" ? "" : value);
            }}
          >
            <SelectTrigger className="w-[150px]">
              <SelectValue placeholder="结果" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="all">全部结果</SelectItem>
              <SelectItem value="success">成功</SelectItem>
              <SelectItem value="failed">失败</SelectItem>
            </SelectContent>
          </Select>
          <Button
            type="button"
            variant="ghost"
            size="sm"
            disabled={runsQuery.isFetching}
            onClick={() => void runsQuery.refetch()}
          >
            <RotateCw className={`size-4 ${runsQuery.isFetching ? "animate-spin" : ""}`} />
            刷新
          </Button>
        </div>

        <div className="rounded-xl border">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>开始时间</TableHead>
                <TableHead>触发方式</TableHead>
                <TableHead>结果</TableHead>
                <TableHead>耗时</TableHead>
                <TableHead>消息</TableHead>
                <TableHead>详情</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {runsQuery.isPending ? (
                Array.from({ length: 4 }).map((_, index) => (
                  <TableRow key={index}>
                    <TableCell colSpan={6}>
                      <Skeleton className="h-9 w-full" />
                    </TableCell>
                  </TableRow>
                ))
              ) : runsQuery.isError ? (
                <TableRow>
                  <TableCell colSpan={5}>
                    <div className="flex flex-col items-center gap-3 py-10 text-center">
                      <p className="text-muted-foreground text-sm">{errorMessage}</p>
                      <Button type="button" variant="outline" size="sm" onClick={() => void runsQuery.refetch()}>
                        重新加载
                      </Button>
                    </div>
                  </TableCell>
                </TableRow>
              ) : ((runsQuery.data?.list ?? []).length) === 0 ? (
                <TableRow>
                  <TableCell colSpan={5}>
                    <div className="text-muted-foreground flex h-32 items-center justify-center text-sm">
                      暂无执行记录
                    </div>
                  </TableCell>
                </TableRow>
              ) : (
                runsQuery.data?.list.map((run) => (
                  <TableRow key={run.id}>
                    <TableCell className="text-muted-foreground text-xs">
                      {formatDateTime(run.startedAt)}
                    </TableCell>
                    <TableCell>
                      <Badge variant="outline" className="font-normal">
                        {run.trigger === "manual" ? "手动" : "定时"}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <Badge variant={run.status === "success" ? "secondary" : "destructive"}>
                        {run.status === "success" ? "成功" : "失败"}
                      </Badge>
                    </TableCell>
                    <TableCell className="text-muted-foreground text-xs">
                      {formatDuration(run.durationMs)}
                    </TableCell>
                    <TableCell>
                      <span className="text-muted-foreground block max-w-md truncate text-xs" title={run.message}>
                        {run.message || "-"}
                      </span>
                    </TableCell>
                    <TableCell>
                      <Button
                        type="button"
                        variant="ghost"
                        size="icon"
                        className="size-8"
                        aria-label="查看执行记录详情"
                        onClick={() => setDetailRun(run)}
                      >
                        <Eye className="size-4" />
                      </Button>
                    </TableCell>
                  </TableRow>
                ))
              )}
            </TableBody>
          </Table>
        </div>

        <DataPagination
          page={page}
          size={size}
          total={runsQuery.data?.total ?? 0}
          isFetching={runsQuery.isFetching}
          onPageChange={setPage}
          onSizeChange={(next) => {
            setPage(1);
            setSize(next);
          }}
        />
      </DialogContent>

      <TaskRunDetailDialog
        open={Boolean(detailRun)}
        onOpenChange={(open) => {
          if (!open) setDetailRun(null);
        }}
        run={detailRun}
      />
    </Dialog>
  );
}

function TaskRunDetailDialog({
  open,
  onOpenChange,
  run,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  run: TaskRun | null;
}) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>执行记录详情</DialogTitle>
          <DialogDescription>任务 {run?.taskName || "-"} 的单次执行信息。</DialogDescription>
        </DialogHeader>
        {run ? (
          <div className="space-y-3 text-sm">
            <div className="flex flex-wrap gap-2">
              <Badge variant={run.status === "success" ? "secondary" : "destructive"}>
                {run.status === "success" ? "成功" : "失败"}
              </Badge>
              <Badge variant="outline">{run.trigger === "manual" ? "手动执行" : "定时执行"}</Badge>
            </div>
            <Detail label="开始时间" value={formatDateTime(run.startedAt)} />
            <Detail label="结束时间" value={formatDateTime(run.finishedAt)} />
            <Detail label="执行耗时" value={formatDuration(run.durationMs)} />
            <Detail label="执行消息" value={run.message || "-"} />
          </div>
        ) : null}
        <DialogFooter>
          <Button type="button" variant="outline" onClick={() => onOpenChange(false)}>
            关闭
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  );
}

function Detail({ label, value }: { label: string; value: string }) {
  return (
    <div className="grid gap-1 border-b pb-3 last:border-0">
      <dt className="text-muted-foreground text-xs">{label}</dt>
      <dd className="break-words">{value}</dd>
    </div>
  );
}
