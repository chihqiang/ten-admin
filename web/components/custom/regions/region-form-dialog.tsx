"use client";

import { useEffect, useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { createRegion, regionLevelLabel, updateRegion } from "@/api/regions";
import type { RegionItem } from "@/api/regions";
import { ApiError } from "@/lib/client";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "@/components/ui/dialog";
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from "@/components/ui/form";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

const schema = z.object({
  level: z.string(),
  provinceCode: z.string(),
  cityCode: z.string(),
  code: z.string().trim().regex(/^\d{6}$/, "行政区划代码必须是 6 位数字"),
  name: z.string().trim().min(1, "请输入行政区划名称"),
  sort: z.string().regex(/^\d+$/, "排序必须是非负整数"),
  status: z.string(),
});

type FormValues = z.infer<typeof schema>;

interface RegionFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  region: RegionItem | null;
  parent: RegionItem | null;
  tree: RegionItem[];
}

function defaultValues(region: RegionItem | null, parent: RegionItem | null): FormValues {
  if (region) {
    return {
      level: String(region.level),
      provinceCode: "",
      cityCode: "",
      code: region.code,
      name: region.name,
      sort: String(region.sort),
      status: String(region.status),
    };
  }
  if (parent) {
    return {
      level: String(parent.level + 1),
      provinceCode: parent.level === 1 ? parent.code : parent.parentCode,
      cityCode: parent.level === 2 ? parent.code : "",
      code: "",
      name: "",
      sort: "0",
      status: "1",
    };
  }
  return {
    level: "1",
    provinceCode: "",
    cityCode: "",
    code: "",
    name: "",
    sort: "0",
    status: "1",
  };
}

export function RegionFormDialog({
  open,
  onOpenChange,
  region,
  parent,
  tree,
}: RegionFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = region === null;
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: defaultValues(region, parent),
  });

  const level = Number(useWatch({ control: form.control, name: "level" }) || "1");
  const provinceCode = useWatch({ control: form.control, name: "provinceCode" });
  const cityCode = useWatch({ control: form.control, name: "cityCode" });

  const provinces = useMemo(
    () => tree.filter((item) => item.level === 1 && item.status === 1),
    [tree]
  );
  const cities = useMemo(() => {
    const province = provinces.find((item) => item.code === provinceCode);
    return (province?.children ?? []).filter(
      (item) => item.level === 2 && item.status === 1
    );
  }, [provinces, provinceCode]);

  useEffect(() => {
    if (open) form.reset(defaultValues(region, parent));
  }, [open, region, parent, form]);

  const onSubmit = (values: FormValues) => {
    if (isCreate) {
      if (values.level === "2" && !values.provinceCode) {
        form.setError("provinceCode", { message: "请选择省份" });
        return;
      }
      if (values.level === "3") {
        if (!values.provinceCode) {
          form.setError("provinceCode", { message: "请选择省份" });
          return;
        }
        if (!values.cityCode) {
          form.setError("cityCode", { message: "请选择城市" });
          return;
        }
      }
    }
    mutation.mutate(values);
  };

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      if (region) {
        return updateRegion(region.id, {
          name: values.name,
          sort: Number(values.sort),
          status: Number(values.status),
        });
      }
      const parentCode =
        values.level === "1"
          ? "0"
          : values.level === "2"
            ? values.provinceCode
            : values.cityCode;
      return createRegion({
        code: values.code,
        parentCode,
        name: values.name,
        sort: Number(values.sort),
        status: Number(values.status),
      });
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["regions"] });
      toast.success(region ? "行政区划已更新" : "行政区划已创建");
      onOpenChange(false);
    },
    onError: (error) => {
      const message =
        error instanceof ApiError ? error.message : "保存行政区划失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  const parentLabel = region
    ? region.parentCode === "0"
      ? "无（省级）"
      : `上级代码 ${region.parentCode}`
    : level === 1
      ? "无（省级）"
      : level === 2
        ? provinces.find((item) => item.code === provinceCode)?.name ?? "请选择省份"
        : cities.find((item) => item.code === cityCode)?.name ?? "请选择城市";

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{isCreate ? "新增行政区划" : "编辑行政区划"}</DialogTitle>
          <DialogDescription>
            {isCreate
              ? "选择层级和上级，代码必须是 6 位数字。"
              : "代码创建后不可修改；可调整名称、排序和状态。"}
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit(onSubmit)}
            noValidate
          >
            {isCreate ? (
              <div className="grid gap-4 sm:grid-cols-3">
                <FormField
                  control={form.control}
                  name="level"
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>层级</FormLabel>
                      <Select
                        value={field.value}
                        onValueChange={(value) => {
                          field.onChange(value);
                          form.setValue("provinceCode", "");
                          form.setValue("cityCode", "");
                        }}
                      >
                        <FormControl>
                          <SelectTrigger className="w-full">
                            <SelectValue />
                          </SelectTrigger>
                        </FormControl>
                        <SelectContent>
                          <SelectItem value="1">省</SelectItem>
                          <SelectItem value="2">市</SelectItem>
                          <SelectItem value="3">区县</SelectItem>
                        </SelectContent>
                      </Select>
                      <FormMessage />
                    </FormItem>
                  )}
                />

                {level >= 2 ? (
                  <FormField
                    control={form.control}
                    name="provinceCode"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>省份</FormLabel>
                        <Select
                          value={field.value}
                          onValueChange={(value) => {
                            field.onChange(value);
                            form.setValue("cityCode", "");
                          }}
                        >
                          <FormControl>
                            <SelectTrigger className="w-full">
                              <SelectValue placeholder="请选择省份" />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            {provinces.map((item) => (
                              <SelectItem key={item.code} value={item.code}>
                                {item.name}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                ) : (
                  <div className="grid gap-2">
                    <Label>上级</Label>
                    <Input value="无（省级）" readOnly disabled />
                  </div>
                )}

                {level === 3 ? (
                  <FormField
                    control={form.control}
                    name="cityCode"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>城市</FormLabel>
                        <Select
                          value={field.value}
                          onValueChange={field.onChange}
                          disabled={!provinceCode}
                        >
                          <FormControl>
                            <SelectTrigger className="w-full">
                              <SelectValue placeholder="请选择城市" />
                            </SelectTrigger>
                          </FormControl>
                          <SelectContent>
                            {cities.map((item) => (
                              <SelectItem key={item.code} value={item.code}>
                                {item.name}
                              </SelectItem>
                            ))}
                          </SelectContent>
                        </Select>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                ) : null}
              </div>
            ) : (
              <div className="grid gap-4 sm:grid-cols-2">
                <div className="grid gap-2">
                  <Label>上级</Label>
                  <Input value={parentLabel} readOnly disabled />
                </div>
                <div className="grid gap-2">
                  <Label>层级</Label>
                  <Input value={regionLevelLabel(level)} readOnly disabled />
                </div>
              </div>
            )}

            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="code"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>行政区划代码</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="例如 110000"
                        inputMode="numeric"
                        maxLength={6}
                        readOnly={!isCreate}
                        disabled={!isCreate}
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>名称</FormLabel>
                    <FormControl>
                      <Input placeholder="例如 北京市" autoFocus {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="sort"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>排序</FormLabel>
                    <FormControl>
                      <Input inputMode="numeric" {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="status"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>状态</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value="1">启用</SelectItem>
                        <SelectItem value="0">停用</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <DialogFooter className="pt-2">
              <Button
                type="button"
                variant="outline"
                disabled={mutation.isPending}
                onClick={() => onOpenChange(false)}
              >
                取消
              </Button>
              <Button type="submit" disabled={mutation.isPending}>
                {mutation.isPending ? <Loader2 className="size-4 animate-spin" /> : null}
                保存
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
