import { redirect } from "next/navigation";
import { defaultAppHrefForRole } from "@/lib/app-access";
import { loadCurrentUser } from "@/lib/server-auth";

export default async function AppIndex() {
  const user = await loadCurrentUser();
  redirect(defaultAppHrefForRole(user?.role));
}
