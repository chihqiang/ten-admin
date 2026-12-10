"use client";

import { Suspense } from "react";
import { LogIn } from "lucide-react";

import { PERMISSIONS } from "@/types/auth";
import { LoginLogTable } from "@/components/custom/security/login-log";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Skeleton } from "@/components/ui/skeleton";
import { usePermission } from "@/hooks/use-permission";

export default function LoginLogPage() {
  return (
    <Suspense fallback={<LoginLogSkeleton />}>
      <LoginLogContent />
    </Suspense>
  );
}

function LoginLogContent() {
  const canRead = usePermission(PERMISSIONS.auditLoginList);

  if (!canRead) {
    return (
      <Alert>
        <LogIn className="size-4" />
        <AlertTitle>没有登录日志权限</AlertTitle>
        <AlertDescription>
          当前账号没有查看登录日志的权限。
        </AlertDescription>
      </Alert>
    );
  }

  return <LoginLogTable />;
}

function LoginLogSkeleton() {
  return (
    <div className="space-y-5">
      <Skeleton className="h-[72px] rounded-xl" />
      <Skeleton className="h-[420px] rounded-xl" />
    </div>
  );
}
