"use client";

import type { UserGroupItem } from "@/api/users";
import { FilterBar } from "@/components/common/filter-bar";
import { DebouncedSearchInput } from "@/components/common/debounced-search-input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

interface UserFiltersProps {
  keyword: string;
  status: string;
  groupId: number;
  groupOptions: UserGroupItem[];
  isFetching: boolean;
  onSearch: (keyword: string) => void;
  onStatusChange: (status: string) => void;
  onGroupChange: (groupId: number) => void;
  onReset: () => void;
}

export function UserFilters({
  keyword,
  status,
  groupId,
  groupOptions,
  isFetching,
  onSearch,
  onStatusChange,
  onGroupChange,
  onReset,
}: UserFiltersProps) {
  return (
    <FilterBar onReset={onReset}>
      <DebouncedSearchInput
        value={keyword}
        onSearch={onSearch}
        placeholder="账号、昵称、手机或邮箱"
        aria-label="搜索用户"
        isSearching={isFetching}
        containerClassName="w-full sm:w-[360px]"
      />

      <Select
        value={groupId ? String(groupId) : "all"}
        onValueChange={(value) => onGroupChange(value === "all" ? 0 : Number(value))}
      >
        <SelectTrigger className="w-full sm:w-[180px]">
          <SelectValue placeholder="用户组" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部用户组</SelectItem>
          {groupOptions.map((group) => (
            <SelectItem key={group.id} value={String(group.id)}>
              {group.name}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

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
