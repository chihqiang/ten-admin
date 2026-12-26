"use client";

import { useMemo } from "react";
import {
  createColumnHelper,
  flexRender,
  tableFeatures,
  useTable,
} from "@tanstack/react-table";
import type { ScheduledTask } from "@/api/tasks";
import { TaskActions } from "@/components/custom/tasks/task-actions";
import {
  TableEmptyRow,
  TableErrorRow,
  TableLoadingRows,
} from "@/components/common/table-states";
import { Badge } from "@/components/ui/badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { formatDateTime, formatRelativeTime } from "@/lib/format";

const features = tableFeatures({});
const helper = createColumnHelper<typeof features, ScheduledTask>();
const EMPTY_TASKS: ScheduledTask[] = [];
const MOBILE_HIDDEN_COLUMNS = new Set(["cronExpr", "lastRunAt"]);

interface TaskTableProps {
  tasks: ScheduledTask[] | undefined;
  isPending: boolean;
  isError: boolean;
  errorMessage: string;
  onRetry: () => void;
  onRun: (task: ScheduledTask) => void;
  onToggleStatus: (task: ScheduledTask, nextStatus: number) => void;
  onShowRuns: (task: ScheduledTask) => void;
  onEdit: (task: ScheduledTask) => void;
  onDelete: (task: ScheduledTask) => void;
}

export function TaskTable({
  tasks,
  isPending,
  isError,
  errorMessage,
  onRetry,
  onRun,
  onToggleStatus,
  onShowRuns,
  onEdit,
  onDelete,
}: TaskTableProps) {
  const columns = useMemo(
    () =>
      helper.columns([
        helper.accessor("name", {
          header: "任务",
          cell: ({ row }) => (
            <div>
              <p className="font-medium">{row.original.name}</p>
              <p className="text-muted-foreground font-mono text-xs">{row.original.handler}</p>
            </div>
          ),
        }),
        helper.accessor("cronExpr", {
          header: "Cron",
          cell: ({ getValue }) => (
            <span className="font-mono text-xs">{getValue()}</span>
          ),
        }),
        helper.accessor("status", {
          header: "状态",
          cell: ({ getValue }) => (
            <Badge variant={getValue() === 1 ? "secondary" : "destructive"}>
              {getValue() === 1 ? "启用" : "禁用"}
            </Badge>
          ),
        }),
        helper.accessor("lastRunAt", {
          header: "最近执行",
          cell: ({ row }) => (
            <div className="min-w-0">
              <div className="flex items-center gap-2">
                <span className="text-muted-foreground text-xs">
                  {row.original.lastRunAt
                    ? formatRelativeTime(row.original.lastRunAt)
                    : "从未执行"}
                </span>
                {row.original.lastStatus ? (
                  <Badge
                    variant={row.original.lastStatus === "success" ? "secondary" : "destructive"}
                    className="text-[10px]"
                  >
                    {row.original.lastStatus === "success" ? "成功" : "失败"}
                  </Badge>
                ) : null}
              </div>
              <p className="text-muted-foreground mt-0.5 max-w-72 truncate text-[11px]">
                {row.original.lastMessage || (row.original.lastRunAt ? formatDateTime(row.original.lastRunAt) : "-")}
              </p>
            </div>
          ),
        }),
        helper.display({
          id: "actions",
          header: "操作",
          cell: ({ row }) => (
            <TaskActions
              task={row.original}
              onRun={onRun}
              onToggleStatus={onToggleStatus}
              onShowRuns={onShowRuns}
              onEdit={onEdit}
              onDelete={onDelete}
            />
          ),
        }),
      ]),
    [onRun, onToggleStatus, onShowRuns, onEdit, onDelete]
  );

  const table = useTable({
    features,
    columns,
    data: tasks ?? EMPTY_TASKS,
  });

  return (
    <Table>
      <TableHeader>
        {table.getHeaderGroups().map((group) => (
          <TableRow key={group.id}>
            {group.headers.map((header) => (
              <TableHead
                key={header.id}
                className={
                  [
                    MOBILE_HIDDEN_COLUMNS.has(header.column.id) ? "hidden md:table-cell" : "",
                    header.column.id === "actions" ? "text-right" : "",
                  ]
                    .filter(Boolean)
                    .join(" ") || undefined
                }
              >
                {header.isPlaceholder
                  ? null
                  : flexRender(header.column.columnDef.header, header.getContext())}
              </TableHead>
            ))}
          </TableRow>
        ))}
      </TableHeader>
      <TableBody>
        {isPending ? (
          <TableLoadingRows colSpan={5} rows={5} />
        ) : isError ? (
          <TableErrorRow colSpan={5} message={errorMessage} onRetry={onRetry} />
        ) : table.getRowModel().rows.length === 0 ? (
          <TableEmptyRow colSpan={5} title="暂无定时任务" />
        ) : (
          table.getRowModel().rows.map((row) => (
            <TableRow key={row.id}>
              {row.getAllCells().map((cell) => (
                <TableCell
                  key={cell.id}
                  className={
                    MOBILE_HIDDEN_COLUMNS.has(cell.column.id) ? "hidden md:table-cell" : undefined
                  }
                >
                  {flexRender(cell.column.columnDef.cell, cell.getContext())}
                </TableCell>
              ))}
            </TableRow>
          ))
        )}
      </TableBody>
    </Table>
  );
}
