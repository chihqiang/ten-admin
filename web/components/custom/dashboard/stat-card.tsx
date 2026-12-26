import type { LucideIcon } from "lucide-react";

import { Card, CardContent } from "@/components/ui/card";
import { cn } from "@/lib/utils";

export type StatTone = "blue" | "emerald" | "violet" | "cyan" | "amber" | "orange" | "rose" | "slate";

const tones: Record<
  StatTone,
  { bar: string; icon: string; blob: string; glow: string }
> = {
  blue: {
    bar: "border-t-blue-500/80",
    icon: "from-blue-500 to-cyan-400 shadow-blue-500/30",
    blob: "bg-blue-500",
    glow: "hover:shadow-blue-500/15",
  },
  emerald: {
    bar: "border-t-emerald-500/80",
    icon: "from-emerald-500 to-teal-400 shadow-emerald-500/30",
    blob: "bg-emerald-500",
    glow: "hover:shadow-emerald-500/15",
  },
  violet: {
    bar: "border-t-violet-500/80",
    icon: "from-violet-500 to-fuchsia-400 shadow-violet-500/30",
    blob: "bg-violet-500",
    glow: "hover:shadow-violet-500/15",
  },
  cyan: {
    bar: "border-t-cyan-500/80",
    icon: "from-cyan-500 to-sky-400 shadow-cyan-500/30",
    blob: "bg-cyan-500",
    glow: "hover:shadow-cyan-500/15",
  },
  amber: {
    bar: "border-t-amber-500/80",
    icon: "from-amber-500 to-yellow-400 shadow-amber-500/30",
    blob: "bg-amber-500",
    glow: "hover:shadow-amber-500/15",
  },
  orange: {
    bar: "border-t-orange-500/80",
    icon: "from-orange-500 to-amber-400 shadow-orange-500/30",
    blob: "bg-orange-500",
    glow: "hover:shadow-orange-500/15",
  },
  rose: {
    bar: "border-t-rose-500/80",
    icon: "from-rose-500 to-pink-400 shadow-rose-500/30",
    blob: "bg-rose-500",
    glow: "hover:shadow-rose-500/15",
  },
  slate: {
    bar: "border-t-slate-500/80",
    icon: "from-slate-600 to-slate-400 shadow-slate-500/30",
    blob: "bg-slate-500",
    glow: "hover:shadow-slate-500/15",
  },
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
        "group relative gap-0 overflow-hidden border-t-2 py-3 transition-all hover:-translate-y-0.5 hover:shadow-lg motion-reduce:hover:translate-y-0",
        colors.bar,
        colors.glow,
        className
      )}
    >
      <span
        aria-hidden
        className={cn(
          "pointer-events-none absolute -top-10 -right-8 size-24 rounded-full opacity-15 blur-2xl transition-opacity group-hover:opacity-35",
          colors.blob
        )}
      />
      <CardContent className="relative flex items-center gap-3 px-4">
        <span
          className={cn(
            "flex size-10 shrink-0 items-center justify-center rounded-xl bg-gradient-to-br text-white shadow-lg",
            colors.icon
          )}
        >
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
