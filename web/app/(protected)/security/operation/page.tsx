"use client";

import { Suspense } from "react";
import { ScrollText } from "lucide-react";

import { PERMISSIONS } from "@/types/auth";
import { OperationLogTable } from "@/components/custom/security/operation-log";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { usePermission } from "@/hooks/use-permission";

export default function OperationLogPage() {
  return (
    <Suspense fallback={<OperationLogSkeleton />}>
      <OperationLogContent />
    </Suspense>
  );
}

function OperationLogContent() {
  const canRead = usePermission(PERMISSIONS.auditOperationList);

  if (!canRead) {
    return (
      <Alert>
        <ScrollText className="size-4" />
        <AlertTitle>没有操作日志权限</AlertTitle>
        <AlertDescription>
          当前账号没有查看操作日志的权限。
        </AlertDescription>
      </Alert>
    );
  }

  return <OperationLogTable />;
}

function OperationLogSkeleton() {
  return (
    <div className="space-y-5">
      <Skeleton className="h-[72px] rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
