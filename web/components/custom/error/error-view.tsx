"use client";

import Link from "next/link";
import { AlertTriangle, Home, RotateCcw } from "lucide-react";

import { Button } from "@/components/ui/button";
import { ROUTES } from "@/types/route";

interface ErrorViewProps {
  error: Error & { digest?: string };
  reset: () => void;
}

export function ErrorView({ error, reset }: ErrorViewProps) {
  return (
    <div className="flex min-h-[60vh] flex-col items-center justify-center px-6 text-center">
      <div className="bg-destructive/10 text-destructive flex size-16 items-center justify-center rounded-2xl">
        <AlertTriangle className="size-7" />
      </div>
      <h1 className="mt-6 text-2xl font-semibold tracking-tight">页面加载失败</h1>
      <p className="text-muted-foreground mt-2 max-w-md text-sm">
        {error.message || "发生了未知错误，请稍后重试。"}
      </p>
      {error.digest ? (
        <p className="text-muted-foreground mt-2 font-mono text-[11px]">
          错误编号：{error.digest}
        </p>
      ) : null}
      <div className="mt-6 flex flex-wrap items-center justify-center gap-2">
        <Button type="button" onClick={reset}>
          <RotateCcw className="size-4" />
          重试
        </Button>
        <Button asChild variant="outline">
          <Link href={ROUTES.dashboard}>
            <Home className="size-4" />
            返回仪表盘
          </Link>
        </Button>
      </div>
    </div>
  );
}
