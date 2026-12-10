import { redirect } from "next/navigation";

import { ROUTES } from "@/types/route";

export default function HomePage() {
  redirect(ROUTES.dashboard);
}
