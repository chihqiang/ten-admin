import { Badge } from "@/components/ui/badge";
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card";
import { Separator } from "@/components/ui/separator";
import type { SystemStatus } from "@/api/dashboard";
import { formatBytes, formatDuration, formatUptime } from "@/lib/format";

export function SystemStatusCard({ status }: { status: SystemStatus }) {
  const redisOk = !status.redis.enabled || status.redis.ok;

  return (
    <Card className="gap-4">
      <CardHeader>
        <div className="flex items-start justify-between gap-3">
          <div>
            <CardTitle>系统状态</CardTitle>
            <CardDescription>运行时、数据库连接池与 Redis。</CardDescription>
          </div>
          <Badge variant={redisOk ? "secondary" : "destructive"}>
            {status.redis.enabled
              ? status.redis.ok
                ? "Redis 正常"
                : "Redis 异常"
              : "未启用 Redis"}
          </Badge>
        </div>
      </CardHeader>
      <CardContent className="space-y-4 text-sm">
        <div className="grid grid-cols-2 gap-3">
          <Info label="Go 版本" value={status.goVersion} />
          <Info label="运行时长" value={formatUptime(status.uptimeSeconds)} />
          <Info label="CPU 核数" value={String(status.numCpu)} />
          <Info label="Goroutine" value={String(status.goroutines)} />
        </div>

        <Separator />

        <div className="space-y-2">
          <p className="text-muted-foreground text-xs font-medium">内存</p>
          <div className="grid grid-cols-2 gap-3">
            <Info label="Heap Alloc" value={formatBytes(status.memory.heapAlloc)} />
            <Info label="Sys" value={formatBytes(status.memory.sys)} />
            <Info label="Heap Objects" value={String(status.memory.heapObjects)} />
            <Info label="GC 次数" value={String(status.memory.numGc)} />
          </div>
        </div>

        <Separator />

        <div className="space-y-2">
          <p className="text-muted-foreground text-xs font-medium">数据库连接池</p>
          {status.db.error ? (
            <p className="text-destructive text-xs">{status.db.error}</p>
          ) : (
            <div className="grid grid-cols-2 gap-3">
              <Info
                label="连接"
                value={`${status.db.openConnections} / ${status.db.maxOpenConnections}`}
              />
              <Info label="使用中" value={String(status.db.inUse)} />
              <Info label="空闲" value={String(status.db.idle)} />
              <Info
                label="等待"
                value={`${status.db.waitCount} / ${formatDuration(status.db.waitDurationMs)}`}
              />
            </div>
          )}
        </div>

        <Separator />

        <div className="grid grid-cols-2 gap-3">
          <Info label="存储驱动" value={status.storage} />
          <Info
            label="Redis 延迟"
            value={status.redis.enabled ? `${status.redis.latencyMs} ms` : "-"}
          />
        </div>
        {status.redis.error ? (
          <p className="text-destructive text-xs">{status.redis.error}</p>
        ) : null}
      </CardContent>
    </Card>
  );
}

function Info({ label, value }: { label: string; value: string }) {
  return (
    <div className="min-w-0">
      <p className="text-muted-foreground text-xs">{label}</p>
      <p className="mt-1 truncate font-mono text-xs font-medium" title={value}>
        {value}
      </p>
    </div>
  );
}
