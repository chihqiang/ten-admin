"use client";

import { useEffect } from "react";

import { formatDocumentTitle } from "@/lib/titles";

/** 设置当前页面标题。 */
export function useDocumentTitle(title?: string | null) {
  useEffect(() => {
    document.title = formatDocumentTitle(title);
  }, [title]);
}
