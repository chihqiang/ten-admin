"use client";

import { FilterBar } from "@/components/common/filter-bar";
import { DebouncedSearchInput } from "@/components/common/debounced-search-input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

interface RoleFiltersProps {
  keyword: string;
  status: string;
  isFetching: boolean;
  onSearch: (keyword: string) => void;
  onStatusChange: (status: string) => void;
  onReset: () => void;
}

export function RoleFilters({
  keyword,
  status,
  isFetching,
  onSearch,
  onStatusChange,
  onReset,
}: RoleFiltersProps) {
  return (
    <FilterBar onReset={onReset}>
      <DebouncedSearchInput
        value={keyword}
        onSearch={onSearch}
        placeholder="角色编码或名称"
        aria-label="搜索角色"
        isSearching={isFetching}
        containerClassName="w-full sm:w-[360px]"
      />

      <Select value={status || "all"} onValueChange={onStatusChange}>
        <SelectTrigger className="w-full sm:w-[150px]">
          <SelectValue placeholder="状态" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部状态</SelectItem>
          <SelectItem value="1">启用</SelectItem>
          <SelectItem value="0">禁用</SelectItem>
        </SelectContent>
      </Select>

    </FilterBar>
  );
}
