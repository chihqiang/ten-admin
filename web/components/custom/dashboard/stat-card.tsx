import type { LucideIcon } from "lucide-react";

import { Card, CardContent } from "@/components/ui/card";
import { cn } from "@/lib/utils";

export type StatTone = "blue" | "emerald" | "violet" | "cyan" | "amber" | "orange" | "rose" | "slate";

const tones: Record<StatTone, { bar: string; icon: string }> = {
  blue: { bar: "border-t-blue-500/70", icon: "bg-blue-500/10 text-blue-600 dark:text-blue-400" },
  emerald: { bar: "border-t-emerald-500/70", icon: "bg-emerald-500/10 text-emerald-600 dark:text-emerald-400" },
  violet: { bar: "border-t-violet-500/70", icon: "bg-violet-500/10 text-violet-600 dark:text-violet-400" },
  cyan: { bar: "border-t-cyan-500/70", icon: "bg-cyan-500/10 text-cyan-600 dark:text-cyan-400" },
  amber: { bar: "border-t-amber-500/70", icon: "bg-amber-500/10 text-amber-600 dark:text-amber-400" },
  orange: { bar: "border-t-orange-500/70", icon: "bg-orange-500/10 text-orange-600 dark:text-orange-400" },
  rose: { bar: "border-t-rose-500/70", icon: "bg-rose-500/10 text-rose-600 dark:text-rose-400" },
  slate: { bar: "border-t-slate-500/70", icon: "bg-slate-500/10 text-slate-600 dark:text-slate-400" },
};

interface StatCardProps {
  title: string;
  value: string;
  description: string;
  icon: LucideIcon;
  tone?: StatTone;
  className?: string;
}

export function StatCard({
  title,
  value,
  description,
  icon: Icon,
  tone = "blue",
  className,
}: StatCardProps) {
  const colors = tones[tone];
  return (
    <Card
      className={cn(
        "gap-0 border-t-2 py-3 shadow-sm transition-all hover:-translate-y-0.5 hover:shadow-md motion-reduce:hover:translate-y-0",
        colors.bar,
        className
      )}
    >
      <CardContent className="flex items-center gap-3 px-4">
        <span className={cn("flex size-10 shrink-0 items-center justify-center rounded-xl", colors.icon)}>
          <Icon className="size-4.5" />
        </span>
        <div className="min-w-0">
          <div className="text-muted-foreground truncate text-xs">{title}</div>
          <div className="mt-0.5 text-xl leading-tight font-semibold tracking-tight">{value}</div>
          <p className="text-muted-foreground mt-0.5 truncate text-[11px]">{description}</p>
        </div>
      </CardContent>
    </Card>
  );
}
