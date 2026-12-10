"use client";

import { useEffect, useRef, useState } from "react";

import { useDebouncedValue } from "@/hooks/use-debounced-value";
import { SearchInput } from "@/components/common/search-input";

interface DebouncedSearchInputProps extends Omit<React.ComponentProps<typeof SearchInput>, "value" | "onChange"> {
  value: string;
  onSearch: (value: string) => void;
  delay?: number;
}

/** 输入即搜索的防抖输入框。 */
export function DebouncedSearchInput({ value, onSearch, delay = 300, ...props }: DebouncedSearchInputProps) {
  const [input, setInput] = useState(value);
  const [lastValue, setLastValue] = useState(value);
  const debounced = useDebouncedValue(input, delay);
  const lastSentRef = useRef(value);

  // 外部重置时同步输入框；在渲染期调整状态，避免多余的一次 effect 渲染。
  if (value !== lastValue) {
    setLastValue(value);
    setInput(value);
  }

  useEffect(() => {
    // 外部重置时 debounced 仍是旧值，不能把旧关键词重新写回去。
    if (debounced === value || debounced === lastSentRef.current) return;
    lastSentRef.current = debounced;
    onSearch(debounced);
  }, [debounced, value, onSearch]);

  return <SearchInput {...props} value={input} onChange={(event) => setInput(event.target.value)} />;
}
