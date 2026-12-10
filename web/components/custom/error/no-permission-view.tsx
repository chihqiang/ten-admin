import Link from "next/link";
import { ShieldAlert } from "lucide-react";

import { Button } from "@/components/ui/button";
import { ROUTES } from "@/types/route";

export function NoPermissionView() {
  return (
    <div className="flex min-h-[50vh] flex-col items-center justify-center px-6 text-center">
      <div className="bg-muted text-muted-foreground flex size-16 items-center justify-center rounded-2xl">
        <ShieldAlert className="size-7" />
      </div>
      <p className="text-muted-foreground mt-6 text-sm font-medium">403</p>
      <h1 className="mt-1 text-2xl font-semibold tracking-tight">没有访问权限</h1>
      <p className="text-muted-foreground mt-2 max-w-sm text-sm">
        当前账号没有访问该页面的权限，请联系管理员分配对应角色。
      </p>
      <Button asChild variant="outline" className="mt-6">
        <Link href={ROUTES.dashboard}>返回仪表盘</Link>
      </Button>
    </div>
  );
}
