import { Skeleton } from "@/components/ui/skeleton";

/** 受保护路由切换时的通用骨架。 */
export default function ProtectedLoading() {
  return (
    <div className="space-y-5" aria-busy="true" aria-label="页面加载中">
      <div className="flex items-center justify-between gap-3">
        <Skeleton className="h-8 w-44" />
        <div className="flex gap-2">
          <Skeleton className="h-9 w-20" />
          <Skeleton className="h-9 w-28" />
        </div>
      </div>
      <Skeleton className="h-10 w-full max-w-xl" />
      <div className="bg-card rounded-xl border p-6">
        <div className="space-y-4">
          {Array.from({ length: 6 }, (_, index) => (
            <div key={index} className="flex items-center gap-4">
              <Skeleton className="size-8 shrink-0 rounded-full" />
              <Skeleton className="h-4 flex-1" />
              <Skeleton className="hidden h-4 w-24 sm:block" />
              <Skeleton className="hidden h-4 w-20 md:block" />
              <Skeleton className="h-8 w-16" />
            </div>
          ))}
        </div>
      </div>
    </div>
  );
}
