"use client";

import { useState } from "react";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { Loader2, Plus } from "lucide-react";
import { toast } from "sonner";

import { LoadingState } from "@/components/common/loading-state";

import { ApiError } from "@/lib/client";
import { getAdminRegionChildren } from "@/api/regions";
import { createAdminUserAddress, listAdminUserAddresses } from "@/api/users";
import type { AdminUserAddress } from "@/api/users";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from "@/components/ui/select";

export interface UserAddressFormValue {
  receiver: string;
  phone: string;
  provinceCode: string;
  cityCode: string;
  districtCode: string;
  detail: string;
  postalCode: string;
  isDefault: boolean;
}

interface UserAddressFormProps {
  userId: number;
  value?: number;
  onChange?: (addressId: number) => void;
  onSaved?: (address: AdminUserAddress) => void;
  onCancel?: () => void;
  initial?: Partial<UserAddressFormValue>;
}

/** 后台通用用户地址选择/新增组件。 */
export function UserAddressForm({ userId, value = 0, onChange, onSaved, onCancel, initial }: UserAddressFormProps) {
  const queryClient = useQueryClient();
  const [forceNew, setForceNew] = useState(false);
  const [form, setForm] = useState<UserAddressFormValue>({
    receiver: initial?.receiver ?? "",
    phone: initial?.phone ?? "",
    provinceCode: initial?.provinceCode ?? "",
    cityCode: initial?.cityCode ?? "",
    districtCode: initial?.districtCode ?? "",
    detail: initial?.detail ?? "",
    postalCode: initial?.postalCode ?? "",
    isDefault: initial?.isDefault ?? false,
  });

  const addresses = useQuery({
    queryKey: ["user-addresses", userId],
    queryFn: () => listAdminUserAddresses(userId),
    enabled: userId > 0,
  });
  const existing = addresses.data ?? [];
  const showNew = forceNew || existing.length === 0;

  const provinces = useQuery({
    queryKey: ["regions", "children", "0"],
    queryFn: () => getAdminRegionChildren("0"),
  });
  const cities = useQuery({
    queryKey: ["regions", "children", form.provinceCode],
    queryFn: () => getAdminRegionChildren(form.provinceCode),
    enabled: Boolean(form.provinceCode),
  });
  const districts = useQuery({
    queryKey: ["regions", "children", form.cityCode],
    queryFn: () => getAdminRegionChildren(form.cityCode),
    enabled: Boolean(form.cityCode),
  });

  const save = useMutation({
    mutationFn: () => createAdminUserAddress(userId, form),
    onSuccess: async (created) => {
      await queryClient.invalidateQueries({ queryKey: ["user-addresses", userId] });
      onChange?.(created.id);
      onSaved?.(created);
      setForceNew(false);
      toast.success("地址已保存");
    },
    onError: (error) => {
      toast.error("地址保存失败", {
        description: error instanceof ApiError ? error.message : "请完整填写地址",
      });
    },
  });

  if (addresses.isPending) {
    return <LoadingState label="加载地址..." className="py-10" />;
  }
  if (addresses.isError) {
    return <div className="text-destructive py-8 text-center text-sm">用户地址加载失败</div>;
  }

  if (!showNew) {
    return (
      <div className="space-y-3">
        <div className="flex items-center justify-between">
          <div className="text-sm font-medium">选择收货地址</div>
          <Button type="button" variant="outline" size="sm" onClick={() => setForceNew(true)}>
            <Plus className="size-4" /> 新增地址
          </Button>
        </div>
        <div className="grid max-h-80 gap-2 overflow-y-auto">
          {existing.map((item, index) => (
            <button
              key={`${item.id || "address"}-${index}`}
              type="button"
              className={`rounded-lg border p-3 text-left transition ${value === item.id ? "border-primary bg-primary/5" : "hover:bg-muted/50"}`}
              onClick={() => onChange?.(item.id)}
            >
              <div className="flex items-center justify-between gap-2">
                <div className="text-sm font-medium">
                  {item.receiver || "未命名收货人"}{" "}
                  <span className="text-muted-foreground font-normal">{item.phone || "未填写手机号"}</span>
                </div>
                {item.isDefault ? <span className="text-primary text-xs">默认</span> : null}
              </div>
              <div className="text-muted-foreground mt-1 text-xs">
                {item.province || item.city || item.district || item.detail
                  ? `${item.province}${item.city}${item.district}${item.detail}`
                  : "地址信息为空"}
              </div>
            </button>
          ))}
        </div>
      </div>
    );
  }

  return (
    <div className="space-y-3 rounded-lg border p-3">
      <div className="flex items-center justify-between">
        <div className="text-sm font-medium">新建收货地址</div>
        {forceNew ? <Button type="button" variant="ghost" size="sm" onClick={() => setForceNew(false)}>返回已有地址</Button> : onCancel ? <Button type="button" variant="ghost" size="sm" onClick={onCancel}>取消</Button> : null}
      </div>
      <div className="grid gap-3 sm:grid-cols-2">
        <div className="grid gap-2"><Label>收货人</Label><Input value={form.receiver} onChange={(event) => setForm({ ...form, receiver: event.target.value })} /></div>
        <div className="grid gap-2"><Label>手机号</Label><Input value={form.phone} onChange={(event) => setForm({ ...form, phone: event.target.value })} /></div>
      </div>
      <div className="grid gap-3 sm:grid-cols-3">
        <div className="grid gap-2">
          <Label>省份</Label>
          <Select value={form.provinceCode || undefined} onValueChange={(value) => setForm({ ...form, provinceCode: value, cityCode: "", districtCode: "" })}>
            <SelectTrigger className="w-full"><SelectValue placeholder="选择省份" /></SelectTrigger>
            <SelectContent>{provinces.data?.map((item) => <SelectItem key={item.code} value={item.code}>{item.name}</SelectItem>)}</SelectContent>
          </Select>
        </div>
        <div className="grid gap-2">
          <Label>城市</Label>
          <Select value={form.cityCode || undefined} onValueChange={(value) => setForm({ ...form, cityCode: value, districtCode: "" })} disabled={!form.provinceCode}>
            <SelectTrigger className="w-full"><SelectValue placeholder="选择城市" /></SelectTrigger>
            <SelectContent>{cities.data?.map((item) => <SelectItem key={item.code} value={item.code}>{item.name}</SelectItem>)}</SelectContent>
          </Select>
        </div>
        <div className="grid gap-2">
          <Label>区县</Label>
          <Select value={form.districtCode || undefined} onValueChange={(value) => setForm({ ...form, districtCode: value })} disabled={!form.cityCode}>
            <SelectTrigger className="w-full"><SelectValue placeholder="选择区县" /></SelectTrigger>
            <SelectContent>{districts.data?.map((item) => <SelectItem key={item.code} value={item.code}>{item.name}</SelectItem>)}</SelectContent>
          </Select>
        </div>
      </div>
      <div className="grid gap-3 sm:grid-cols-[minmax(0,1fr)_140px]">
        <div className="grid gap-2"><Label>详细地址</Label><Input value={form.detail} onChange={(event) => setForm({ ...form, detail: event.target.value })} /></div>
        <div className="grid gap-2"><Label>邮编</Label><Input value={form.postalCode} onChange={(event) => setForm({ ...form, postalCode: event.target.value })} /></div>
      </div>
      <div className="flex justify-end">
        <Button type="button" size="sm" onClick={() => save.mutate()} disabled={save.isPending}>
          {save.isPending ? <Loader2 className="mr-1 size-4 animate-spin" /> : null}
          保存地址
        </Button>
      </div>
    </div>
  );
}
