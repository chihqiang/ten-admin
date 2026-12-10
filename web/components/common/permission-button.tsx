"use client";

import { Button } from "@/components/ui/button";
import { useAuthStore } from "@/lib/stores";
import type { Permission } from "@/types/auth";

type ButtonProps = React.ComponentProps<typeof Button>;

interface PermissionButtonProps extends ButtonProps {
  permission: Permission | Permission[];
  match?: "any" | "all";
}

/** 按权限显示或禁用按钮。 */
export function PermissionButton({
  permission,
  match = "any",
  ...props
}: PermissionButtonProps) {
  const hasPermission = useAuthStore((state) => state.hasPermission);
  const required = Array.isArray(permission) ? permission : [permission];
  const allowed =
    required.length === 0 ||
    (match === "all"
      ? required.every(hasPermission)
      : required.some(hasPermission));

  if (!allowed) return null;

  return <Button {...props} />;
}
