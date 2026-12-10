"use client";

import * as React from "react";
import { Loader2, Search } from "lucide-react";

import { Input } from "@/components/ui/input";
import { cn } from "@/lib/utils";

interface SearchInputProps extends React.ComponentProps<typeof Input> {
  /** 外层容器样式，用于控制宽度（如 sm:w-72）。 */
  containerClassName?: string;
  /** 是否在右侧显示加载指示。 */
  isSearching?: boolean;
}

/**
 * 统一的搜索输入框：左侧搜索图标、输入框内边距与菜单管理一致。
 *
 * 仍作为普通表单控件使用；在表单内按回车会触发表单的 requestSubmit()，
 * 因此去掉独立搜索按钮后键盘提交仍然可用。
 */
/** 带搜索图标的输入框。 */
export function SearchInput({
  className,
  containerClassName,
  isSearching,
  onKeyDown,
  ...props
}: SearchInputProps) {
  return (
    <div className={cn("relative w-full", containerClassName)}>
      <Search className="text-muted-foreground pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2" />
      <Input
        {...props}
        className={cn("pl-9", isSearching && "pr-9", className)}
        onKeyDown={(event) => {
          onKeyDown?.(event);
          if (event.key === "Enter") {
            event.preventDefault();
            event.currentTarget.form?.requestSubmit();
          }
        }}
      />
      {isSearching ? (
        <Loader2 className="text-muted-foreground absolute top-1/2 right-3 size-4 -translate-y-1/2 animate-spin" />
      ) : null}
    </div>
  );
}
