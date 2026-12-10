import Link from "next/link";
import { Compass, Home } from "lucide-react";

import { Button } from "@/components/ui/button";
import { ROUTES } from "@/types/route";

export function NotFoundView() {
  return (
    <div className="flex min-h-[60vh] flex-col items-center justify-center px-6 text-center">
      <div className="bg-muted text-muted-foreground flex size-16 items-center justify-center rounded-2xl">
        <Compass className="size-7" />
      </div>
      <p className="text-muted-foreground mt-6 text-sm font-medium">404</p>
      <h1 className="mt-1 text-2xl font-semibold tracking-tight">页面不存在</h1>
      <p className="text-muted-foreground mt-2 max-w-sm text-sm">
        你访问的页面可能已被移除，或者当前没有对应的菜单和路由。
      </p>
      <Button asChild className="mt-6">
        <Link href={ROUTES.dashboard}>
          <Home className="size-4" />
          返回仪表盘
        </Link>
      </Button>
    </div>
  );
}
