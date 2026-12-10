"use client";

import { ListPage } from "@/components/common/list-page";
import { PERMISSIONS } from "@/types/auth";
import { Suspense, useMemo, useState } from "react";
import { keepPreviousData, useQuery } from "@tanstack/react-query";
import { Plus } from "lucide-react";
import {
  parseAsInteger,
  parseAsString,
  useQueryStates,
} from "nuqs";

import { getTaskHandlers, listTasks } from "@/api/tasks";
import type { ScheduledTask, TaskListParams } from "@/api/tasks";
import { ApiError } from "@/lib/client";
import { PageHeader } from "@/components/common/page-header";
import { DataPagination } from "@/components/common/data-pagination";
import { FilterBar } from "@/components/common/filter-bar";
import { PermissionButton } from "@/components/common/permission-button";
import {
  DeleteTaskDialog,
  RunTaskDialog,
  TaskStatusDialog,
} from "@/components/custom/tasks/task-action-dialogs";
import { TaskFormDialog } from "@/components/custom/tasks/task-form-dialog";
import { TaskRunsDialog } from "@/components/custom/tasks/task-runs-dialog";
import { TaskTable } from "@/components/custom/tasks/task-table";
import { DebouncedSearchInput } from "@/components/common/debounced-search-input";
import { Card, CardContent } from "@/components/ui/card";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { Skeleton } from "@/components/ui/skeleton";

const taskSearchParams = {
  page: parseAsInteger.withDefault(1),
  size: parseAsInteger.withDefault(20),
  keyword: parseAsString.withDefault(""),
  status: parseAsString.withDefault(""),
};

export default function TaskPage() {
  return (
    <Suspense fallback={<TaskPageSkeleton />}>
      <TaskPageContent />
    </Suspense>
  );
}

function TaskPageContent() {
  const [filters, setFilters] = useQueryStates(taskSearchParams, {
    history: "replace",
  });
  const [formOpen, setFormOpen] = useState(false);
  const [editingTask, setEditingTask] = useState<ScheduledTask | null>(null);
  const [runTarget, setRunTarget] = useState<ScheduledTask | null>(null);
  const [runsTarget, setRunsTarget] = useState<ScheduledTask | null>(null);
  const [deleteTarget, setDeleteTarget] = useState<ScheduledTask | null>(null);
  const [statusTarget, setStatusTarget] = useState<{
    task: ScheduledTask;
    nextStatus: number;
  } | null>(null);

  const params: TaskListParams = useMemo(
    () => ({
      page: filters.page,
      size: filters.size,
      keyword: filters.keyword || undefined,
      status: filters.status ? Number(filters.status) : undefined,
    }),
    [filters.page, filters.size, filters.keyword, filters.status]
  );

  const tasksQuery = useQuery({
    queryKey: ["tasks", params],
    queryFn: () => listTasks(params),
    placeholderData: keepPreviousData,
  });
  const handlersQuery = useQuery({
    queryKey: ["tasks", "handlers"],
    queryFn: getTaskHandlers,
    staleTime: 5 * 60_000,
  });

  const errorMessage =
    tasksQuery.error instanceof ApiError
      ? tasksQuery.error.message
      : "定时任务加载失败，请稍后重试。";

  return (
    <ListPage
      header={(
      <PageHeader title="定时任务" refreshing={tasksQuery.isFetching} onRefresh={() => void tasksQuery.refetch()}>
        <PermissionButton
          type="button"
          size="sm"
          permission={PERMISSIONS.taskCreate}
          onClick={() => {
            setEditingTask(null);
            setFormOpen(true);
          }}
        >
          <Plus className="size-4" />
新增任务
        </PermissionButton>
      </PageHeader>
      )}
      filters={(
      <FilterBar onReset={() => setFilters({ page: 1, keyword: "", status: "" })}>
        <DebouncedSearchInput
          value={filters.keyword}
          onSearch={(keyword) => setFilters({ page: 1, keyword })}
          placeholder="任务名称或处理器"
          aria-label="搜索任务"
          isSearching={tasksQuery.isFetching}
          containerClassName="w-full sm:w-[360px]"
        />
        <Select
          value={filters.status || "all"}
          onValueChange={(value) =>
            setFilters({ page: 1, status: value === "all" ? "" : value })
          }
        >
          <SelectTrigger className="w-full sm:w-[150px]">
            <SelectValue placeholder="状态" />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">全部状态</SelectItem>
            <SelectItem value="1">启用</SelectItem>
            <SelectItem value="0">禁用</SelectItem>
          </SelectContent>
        </Select>
      </FilterBar>
      )}
    >

      <Card>
        <CardContent className="space-y-4">
          <TaskTable
            tasks={tasksQuery.data?.list}
            isPending={tasksQuery.isPending}
            isError={tasksQuery.isError && !tasksQuery.data}
            errorMessage={errorMessage}
            onRetry={() => void tasksQuery.refetch()}
            onRun={setRunTarget}
            onToggleStatus={(task, nextStatus) =>
              setStatusTarget({ task, nextStatus })
            }
            onShowRuns={setRunsTarget}
            onEdit={(task) => {
              setEditingTask(task);
              setFormOpen(true);
            }}
            onDelete={setDeleteTarget}
          />
          <DataPagination
            page={filters.page}
            size={filters.size}
            total={tasksQuery.data?.total ?? 0}
            isFetching={tasksQuery.isFetching}
            onPageChange={(page) => setFilters({ page })}
            onSizeChange={(size) => setFilters({ page: 1, size })}
          />
        </CardContent>
      </Card>

      <TaskFormDialog
        open={formOpen}
        onOpenChange={setFormOpen}
        task={editingTask}
        handlers={handlersQuery.data ?? []}
      />
      <RunTaskDialog
        open={Boolean(runTarget)}
        onOpenChange={(open) => {
          if (!open) setRunTarget(null);
        }}
        task={runTarget}
      />
      <TaskStatusDialog
        open={Boolean(statusTarget)}
        onOpenChange={(open) => {
          if (!open) setStatusTarget(null);
        }}
        task={statusTarget?.task ?? null}
        nextStatus={statusTarget?.nextStatus ?? null}
      />
      <TaskRunsDialog
        key={runsTarget?.id ?? "empty"}
        open={Boolean(runsTarget)}
        onOpenChange={(open) => {
          if (!open) setRunsTarget(null);
        }}
        task={runsTarget}
      />
      <DeleteTaskDialog
        open={Boolean(deleteTarget)}
        onOpenChange={(open) => {
          if (!open) setDeleteTarget(null);
        }}
        task={deleteTarget}
      />
    </ListPage>
  );
}

function TaskPageSkeleton() {
  return (
    <div className="space-y-5">
      <div className="space-y-2">
        <Skeleton className="h-8 w-32" />
        <Skeleton className="h-4 w-80" />
      </div>
      <Skeleton className="h-20 rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
