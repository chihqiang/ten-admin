"use client";

import { useEffect, useState } from "react";
import {
  Area,
  AreaChart,
  ResponsiveContainer,
} from "recharts";

import type { SystemStatus } from "@/api/dashboard";
import { Card, CardContent } from "@/components/ui/card";

interface MetricSample {
  at: number;
  label: string;
  heap: number;
  goroutines: number;
  db: number;
}

export function MetricTrends({
  status,
  dataUpdatedAt,
}: {
  status: SystemStatus;
  dataUpdatedAt: number;
}) {
  const [samples, setSamples] = useState<MetricSample[]>([]);

  useEffect(() => {
    if (!dataUpdatedAt) return;
    const timer = window.setTimeout(() => {
      setSamples((current) => {
        if (current.at(-1)?.at === dataUpdatedAt) return current;
        return [
          ...current,
          {
            at: dataUpdatedAt,
            label: new Date(dataUpdatedAt).toLocaleTimeString("zh-CN", {
              hour12: false,
              hour: "2-digit",
              minute: "2-digit",
              second: "2-digit",
            }),
            heap: Number((status.memory.heapAlloc / 1024 / 1024).toFixed(1)),
            goroutines: status.goroutines,
            db: status.db.inUse,
          },
        ].slice(-30);
      });
    }, 0);
    return () => window.clearTimeout(timer);
  }, [status, dataUpdatedAt]);

  const heap = Number((status.memory.heapAlloc / 1024 / 1024).toFixed(1));

  return (
    <div className="grid gap-4 sm:grid-cols-3">
      <MetricCard
        title="Heap 内存"
        value={`${heap} MB`}
        data={samples}
        dataKey="heap"
        color="var(--chart-1)"
      />
      <MetricCard
        title="Goroutine"
        value={String(status.goroutines)}
        data={samples}
        dataKey="goroutines"
        color="var(--chart-2)"
      />
      <MetricCard
        title="DB 使用连接"
        value={`${status.db.inUse} / ${status.db.maxOpenConnections}`}
        data={samples}
        dataKey="db"
        color="var(--chart-4)"
      />
    </div>
  );
}

function MetricCard({
  title,
  value,
  data,
  dataKey,
  color,
}: {
  title: string;
  value: string;
  data: MetricSample[];
  dataKey: "heap" | "goroutines" | "db";
  color: string;
}) {
  return (
    <Card className="gap-2 py-4">
      <CardContent className="px-4">
        <div className="flex items-baseline justify-between gap-2">
          <span className="text-muted-foreground text-xs">{title}</span>
          <span className="text-lg font-semibold tracking-tight">{value}</span>
        </div>
        <div className="mt-2 h-14 w-full">
          <ResponsiveContainer width="100%" height="100%">
            <AreaChart data={data} margin={{ top: 4, right: 0, bottom: 0, left: 0 }}>
              <Area
                type="monotone"
                dataKey={dataKey}
                stroke={color}
                strokeWidth={1.5}
                fill={color}
                fillOpacity={0.12}
                isAnimationActive={false}
                dot={data.length === 1 ? { r: 2, fill: color } : false}
              />
            </AreaChart>
          </ResponsiveContainer>
        </div>
        <p className="text-muted-foreground mt-1 text-[10px]">
          {data.length > 0 ? `${data.length} 个采样点` : "等待采样..."}
        </p>
      </CardContent>
    </Card>
  );
}
