"use client";

import { createContext, useContext } from "react";

import type { TenUINode } from "@/components/tenui/types";

/** 协议列表与表单弹窗之间的控制器。 */
export interface TenUIFormContextValue {
  /** 页面内的表单协议节点。 */
  form?: TenUINode;
  /** 最近一次新增表单的预填值，例如父级 ID。 */
  preset?: Record<string, unknown>;
  /** 打开新增表单，可带父级等预填值。 */
  openCreate: (preset?: Record<string, unknown>) => void;
  /** 打开编辑表单。 */
  openEdit: (row: Record<string, unknown>) => void;
}

/** 页面级表单上下文；不在页面内时为 null。 */
export const TenUIFormContext = createContext<TenUIFormContextValue | null>(null);

/** 读取当前页面的表单控制器。 */
export function useTenUIForm() {
  return useContext(TenUIFormContext);
}
