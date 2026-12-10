"use client";

import type { RoleOption } from "@/api/roles";
import { FilterBar } from "@/components/common/filter-bar";
import { DebouncedSearchInput } from "@/components/common/debounced-search-input";
import { Checkbox } from "@/components/ui/checkbox";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import type { FlatDeptOption } from "@/api/depts";
import { formatDeptLabel } from "@/api/depts";

interface AccountFiltersProps {
  keyword: string;
  status: string;
  deptId: number;
  roleCode: string;
  includeChildDepts: boolean;
  deptOptions: FlatDeptOption[];
  roleOptions: RoleOption[];
  isFetching: boolean;
  onSearch: (keyword: string) => void;
  onStatusChange: (status: string) => void;
  onDeptChange: (deptId: number) => void;
  onRoleChange: (roleCode: string) => void;
  onIncludeChildDeptsChange: (checked: boolean) => void;
  onReset: () => void;
}

export function AccountFilters({
  keyword,
  status,
  deptId,
  roleCode,
  includeChildDepts,
  deptOptions,
  roleOptions,
  isFetching,
  onSearch,
  onStatusChange,
  onDeptChange,
  onRoleChange,
  onIncludeChildDeptsChange,
  onReset,
}: AccountFiltersProps) {
  return (
    <FilterBar onReset={onReset}>
      <DebouncedSearchInput
        value={keyword}
        onSearch={onSearch}
        placeholder="账号、昵称或邮箱"
        aria-label="搜索账号"
        isSearching={isFetching}
        containerClassName="w-full sm:w-[360px]"
      />

      <Select
        value={status || "all"}
        onValueChange={onStatusChange}
      >
        <SelectTrigger className="w-full sm:w-[150px]">
          <SelectValue placeholder="状态" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部状态</SelectItem>
          <SelectItem value="1">启用</SelectItem>
          <SelectItem value="0">禁用</SelectItem>
        </SelectContent>
      </Select>

      <Select
        value={deptId ? String(deptId) : "all"}
        onValueChange={(value) => onDeptChange(value === "all" ? 0 : Number(value))}
      >
        <SelectTrigger className="w-full sm:w-[180px]">
          <SelectValue placeholder="部门" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部部门</SelectItem>
          {deptOptions.map((dept) => (
            <SelectItem key={dept.id} value={String(dept.id)}>
              {formatDeptLabel(dept)}
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      <Select
        value={roleCode || "all"}
        onValueChange={(value) => onRoleChange(value === "all" ? "" : value)}
      >
        <SelectTrigger className="w-full sm:w-[180px]">
          <SelectValue placeholder="角色" />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部角色</SelectItem>
          {roleOptions.map((role) => (
            <SelectItem key={role.id} value={role.code}>
              {role.name}（{role.code}）
            </SelectItem>
          ))}
        </SelectContent>
      </Select>

      <div className="flex items-center gap-2">
        <Checkbox
          id="include-child-depts"
          checked={includeChildDepts}
          disabled={!deptId}
          onCheckedChange={(checked) => onIncludeChildDeptsChange(checked === true)}
        />
        <Label
          htmlFor="include-child-depts"
          className="text-muted-foreground cursor-pointer text-xs font-normal"
        >
          含下级部门
        </Label>
      </div>
    </FilterBar>
  );
}
