import { AuthGuard } from "@/components/custom/auth/auth-guard";
import { AdminShell } from "@/components/custom/layout/admin-shell";

export default function ProtectedLayout({
  children,
}: Readonly<{
  children: React.ReactNode;
}>) {
  return (
    <AuthGuard>
      <AdminShell>{children}</AdminShell>
    </AuthGuard>
  );
}
