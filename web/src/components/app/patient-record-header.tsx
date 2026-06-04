import Link from "next/link";
import { clsx } from "clsx";

export function PatientRecordHeader({
  name,
  meta,
  backHref,
  backLabel = "← Back",
  className,
}: {
  name: string;
  meta?: string;
  backHref?: string;
  backLabel?: string;
  className?: string;
}) {
  const initials = name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((w) => w[0]?.toUpperCase() ?? "")
    .join("");

  return (
    <div className={clsx("space-y-4", className)}>
      {backHref ? (
        <Link href={backHref} className="link-accent text-sm">
          {backLabel}
        </Link>
      ) : null}
      <div className="flex items-center gap-4 rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)] p-5 shadow-[var(--shadow-panel)]">
        <span
          className="flex h-14 w-14 shrink-0 items-center justify-center rounded-full bg-[var(--sidebar)] text-lg font-semibold text-[var(--accent)]"
          aria-hidden
        >
          {initials || "?"}
        </span>
        <div className="min-w-0">
          <h1 className="truncate text-xl font-semibold tracking-tight text-[var(--ink)] sm:text-2xl">
            {name}
          </h1>
          {meta ? (
            <p className="mt-1 text-sm text-[var(--muted)]">{meta}</p>
          ) : null}
        </div>
      </div>
    </div>
  );
}
