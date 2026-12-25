"use client";

import { useQuery } from "@tanstack/react-query";

import { getPermissionGroups } from "@/api/permissions";
import { FilterBar } from "@/components/common/filter-bar";
import { SearchableSelect, type SearchableOption } from "@/components/common/searchable-select";
import { DebouncedSearchInput } from "@/components/common/debounced-search-input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

interface PermissionFiltersProps {
  keyword: string;
  status: string;
  groupId: string;
  isFetching: boolean;
  onSearch: (keyword: string) => void;
  onStatusChange: (status: string) => void;
  onGroupChange: (groupId: string) => void;
  onReset: () => void;
}

export function PermissionFilters({
  keyword,
  status,
  groupId,
  isFetching,
  onSearch,
  onStatusChange,
  onGroupChange,
  onReset,
}: PermissionFiltersProps) {
  const groupsQuery = useQuery({
    queryKey: ["permissions", "groups"],
    queryFn: getPermissionGroups,
    staleTime: 60_000,
  });

  const groupOptions: SearchableOption[] = [
    { value: -1, label: "全部分组" },
    { value: 0, label: "未分组" },
    ...(groupsQuery.data ?? []).map((group) => ({
      value: group.id,
      label: group.name,
    })),
  ];

  return (
    <FilterBar onReset={onReset}>
      <DebouncedSearchInput
        value={keyword}
        onSearch={onSearch}
        placeholder="权限名称或权限码"
        aria-label="搜索权限"
        isSearching={isFetching}
        containerClassName="w-full sm:w-[360px]"
      />

      <SearchableSelect
        value={groupId === "" ? -1 : Number(groupId)}
        onChange={(value) => onGroupChange(value === -1 ? "all" : String(value))}
        options={groupOptions}
        placeholder="全部分组"
        searchPlaceholder="搜索分组"
        className="w-full sm:w-[170px]"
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
