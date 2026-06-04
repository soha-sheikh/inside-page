import { redirect } from "next/navigation";
import { AppWorkspace } from "@/components/app/app-workspace";
import { loadCurrentUser } from "@/lib/server-auth";

export default async function AppLayout({
  children,
}: {
  children: React.ReactNode;
}) {
  const user = await loadCurrentUser();
  if (!user) redirect("/login");

  return <AppWorkspace user={user}>{children}</AppWorkspace>;
}

export async function generateMetadata() {
  return { title: "Console" };
}
