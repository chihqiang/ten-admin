"use client";

/**
 * TenUI 协议筛选控件。
 *
 * search/date 直接渲染输入框；select 支持 optionsApi 动态加载。
 */

import { useQuery } from "@tanstack/react-query";

import { client } from "@/lib/client";
import { SearchInput } from "@/components/common/search-input";
import { Input } from "@/components/ui/input";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";
import type { TenUIFilter } from "@/components/tenui/types";

interface TenUIFilterFieldProps {
  /** 协议声明的筛选项。 */
  filter: TenUIFilter;
  /** 当前筛选值。 */
  value: string;
  /** 值变化回调。 */
  onChange: (value: string) => void;
}

/** 协议列表筛选项。 */
export function TenUIFilterField({ filter, value, onChange }: TenUIFilterFieldProps) {
  const optionsQuery = useQuery({
    queryKey: ["protocol-filter-options", filter.optionsApi],
    queryFn: () => client.get<Array<{ label: string; value: string | number }>>(filter.optionsApi!.replace(/^\/+/, "")),
    enabled: Boolean(filter.optionsApi),
    staleTime: 30_000,
  });

  if (filter.type === "search") {
    return (
      <SearchInput
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={filter.label || "搜索"}
        containerClassName="sm:w-60"
      />
    );
  }
  if (filter.type === "date") {
    return <Input type="date" value={value} onChange={(event) => onChange(event.target.value)} className="sm:w-40" aria-label={filter.label} />;
  }
  const options = optionsQuery.data ?? [];
  return (
    <Select value={value || undefined} onValueChange={onChange}>
      <SelectTrigger className="w-full sm:w-40"><SelectValue placeholder={filter.label || "请选择"} /></SelectTrigger>
      <SelectContent>
        {options.map((option) => <SelectItem key={String(option.value)} value={String(option.value)}>{option.label}</SelectItem>)}
      </SelectContent>
    </Select>
  );
}
