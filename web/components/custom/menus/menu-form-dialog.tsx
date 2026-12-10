"use client";

import { useEffect, useMemo } from "react";
import { zodResolver } from "@hookform/resolvers/zod";
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { Loader2 } from "lucide-react";
import { useForm, useWatch } from "react-hook-form";
import { toast } from "sonner";
import { z } from "zod";

import { createMenu, updateMenu } from "@/api/menus";
import type { MenuOption } from "@/api/menus";
import { MenuType } from "@/api/menus";
import { ApiError } from "@/lib/client";
import { ROUTES } from "@/types/route";
import { MenuParentSelect } from "@/components/custom/menus/menu-parent-select";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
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
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";

function buildSchema() {
  return z
    .object({
      parentId: z.string(),
      type: z.string(),
      name: z.string().trim().min(1, "请输入名称"),
      permission: z.string().trim(),
      path: z.string().trim(),
      icon: z.string().trim(),
      component: z.string().trim(),
      redirect: z.string().trim(),
      hidden: z.boolean(),
      keepAlive: z.boolean(),
      sort: z.string().regex(/^\d+$/, "排序必须是非负整数"),
      status: z.string(),
    })
    .superRefine((values, ctx) => {
      if (values.type === String(MenuType.Button) && !values.permission) {
        ctx.addIssue({
          code: "custom",
          path: ["permission"],
          message: "按钮类型必须填写权限码",
        });
      }
    });
}

type FormValues = z.infer<ReturnType<typeof buildSchema>>;

interface MenuFormDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  menu: MenuOption | null;
  initialParentId: number;
}

function defaultValues(menu: MenuOption | null, initialParentId: number): FormValues {
  return {
    parentId: String(menu?.parentId ?? initialParentId ?? 0),
    type: String(menu?.type ?? MenuType.Menu),
    name: menu?.name ?? "",
    permission: menu?.permission ?? "",
    path: menu?.path ?? "",
    icon: menu?.icon ?? "",
    component: menu?.component ?? "",
    redirect: menu?.redirect ?? "",
    hidden: menu?.hidden ?? false,
    keepAlive: menu?.keepAlive ?? false,
    sort: String(menu?.sort ?? 0),
    status: String(menu?.status ?? 1),
  };
}

export function MenuFormDialog({
  open,
  onOpenChange,
  menu,
  initialParentId,
}: MenuFormDialogProps) {
  const queryClient = useQueryClient();
  const isCreate = menu === null;
  const schema = useMemo(() => buildSchema(), []);
  const form = useForm<FormValues>({
    resolver: zodResolver(schema),
    defaultValues: defaultValues(menu, initialParentId),
  });
  const menuType = useWatch({ control: form.control, name: "type" });
  const isButton = menuType === String(MenuType.Button);

  useEffect(() => {
    if (open) form.reset(defaultValues(menu, initialParentId));
  }, [open, menu, initialParentId, form]);

  const mutation = useMutation({
    mutationFn: (values: FormValues) => {
      const payload = {
        parentId: Number(values.parentId),
        type: Number(values.type) as MenuType,
        name: values.name,
        permission: values.permission,
        path: values.path,
        icon: values.icon,
        component: values.component,
        redirect: values.redirect,
        hidden: values.hidden,
        keepAlive: values.keepAlive,
        sort: Number(values.sort),
        status: Number(values.status),
      };
      if (menu) return updateMenu(menu.id, payload);
      return createMenu(payload);
    },
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: ["menus"] });
      void queryClient.invalidateQueries({ queryKey: ["auth", "profile"] });
      toast.success(menu ? "菜单已更新" : "菜单已创建");
      onOpenChange(false);
    },
    onError: (error) => {
      const message = error instanceof ApiError ? error.message : "保存菜单失败，请稍后重试";
      toast.error("保存失败", { description: message });
    },
  });

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-h-[90vh] overflow-y-auto sm:max-w-xl">
        <DialogHeader>
          <DialogTitle>{isCreate ? "新增菜单" : "编辑菜单"}</DialogTitle>
          <DialogDescription>
            菜单用于导航页面，按钮用于承载接口权限码。
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form
            className="space-y-4"
            onSubmit={form.handleSubmit((values) => mutation.mutate(values))}
            noValidate
          >
            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="parentId"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>上级菜单</FormLabel>
                    {/* 选择器内部按层/搜索加载，并自动排除自身与下级。 */}
                    <FormControl>
                      <MenuParentSelect
                        value={Number(field.value)}
                        currentMenuId={menu?.id}
                        onChange={(parentID) => field.onChange(String(parentID))}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="type"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>类型</FormLabel>
                    <Select value={field.value} onValueChange={field.onChange}>
                      <FormControl>
                        <SelectTrigger className="w-full">
                          <SelectValue />
                        </SelectTrigger>
                      </FormControl>
                      <SelectContent>
                        <SelectItem value={String(MenuType.Menu)}>菜单</SelectItem>
                        <SelectItem value={String(MenuType.Button)}>按钮</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>名称</FormLabel>
                    <FormControl>
                      <Input placeholder={isButton ? "例如 新增账号" : "例如 账号管理"} {...field} />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
              <FormField
                control={form.control}
                name="permission"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>权限码</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="例如 system:account:create"
                        className="font-mono"
                        {...field}
                      />
                    </FormControl>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {!isButton ? (
              <>
                <div className="grid gap-4 sm:grid-cols-2">
                  <FormField
                    control={form.control}
                    name="path"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>路由路径</FormLabel>
                        <FormControl>
                          <Input placeholder={ROUTES.accounts} {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name="icon"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>图标</FormLabel>
                        <FormControl>
                          <Input placeholder="例如 Users" {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>

                <div className="grid gap-4 sm:grid-cols-2">
                  <FormField
                    control={form.control}
                    name="component"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>组件路径</FormLabel>
                        <FormControl>
                          <Input placeholder="可选" {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                  <FormField
                    control={form.control}
                    name="redirect"
                    render={({ field }) => (
                      <FormItem>
                        <FormLabel>重定向</FormLabel>
                        <FormControl>
                          <Input placeholder="可选" {...field} />
                        </FormControl>
                        <FormMessage />
                      </FormItem>
                    )}
                  />
                </div>
              </>
            ) : null}

            <div className="grid gap-4 sm:grid-cols-2">
              <FormField
                control={form.control}
                name="sort"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>排序</FormLabel>
                    <FormControl>
                      <Input type="number" min={0} {...field} />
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
                        <SelectItem value="0">禁用</SelectItem>
                      </SelectContent>
                    </Select>
                    <FormMessage />
                  </FormItem>
                )}
              />
            </div>

            {!isButton ? (
              <div className="flex flex-wrap gap-6">
                <FormField
                  control={form.control}
                  name="hidden"
                  render={({ field }) => (
                    <FormItem className="flex flex-row items-center gap-2 space-y-0">
                      <FormControl>
                        <Checkbox
                          checked={field.value}
                          onCheckedChange={(value) => field.onChange(value === true)}
                        />
                      </FormControl>
                      <FormLabel className="cursor-pointer font-normal">隐藏菜单</FormLabel>
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name="keepAlive"
                  render={({ field }) => (
                    <FormItem className="flex flex-row items-center gap-2 space-y-0">
                      <FormControl>
                        <Checkbox
                          checked={field.value}
                          onCheckedChange={(value) => field.onChange(value === true)}
                        />
                      </FormControl>
                      <FormLabel className="cursor-pointer font-normal">页面缓存</FormLabel>
                    </FormItem>
                  )}
                />
              </div>
            ) : null}

            <DialogFooter>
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
