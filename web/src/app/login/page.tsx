import type { Metadata } from "next";
import Link from "next/link";
import { Suspense } from "react";
import { LoginForm } from "./login-form";

export const metadata: Metadata = {
  title: "Sign in",
  description: "Authorised access to the IPD console.",
};

export default function LoginPage() {
  return (
    <div className="mx-auto flex min-h-screen max-w-md flex-col justify-center px-6 py-16">
      <Link
        href="/"
        className="mb-10 text-sm text-[var(--muted)] transition hover:text-[var(--accent)]"
      >
        ← Home
      </Link>
      <div className="rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)] p-8 shadow-[var(--shadow-panel)]">
        <div className="mb-6 flex h-12 w-12 items-center justify-center rounded-xl bg-[var(--accent)] text-sm font-bold text-white shadow-[var(--shadow-card)]">
          IQ
        </div>
        <h1 className="text-xl font-semibold tracking-tight text-[var(--ink)]">
          Sign in
        </h1>
        <p className="mt-2 text-sm leading-relaxed text-[var(--muted)]">
          Sign in with the account your organisation issued.
        </p>
        <div className="mt-8">
          <Suspense fallback={<p className="text-sm text-[var(--muted)]">Loading…</p>}>
            <LoginForm />
          </Suspense>
        </div>
      </div>
    </div>
  );
}
