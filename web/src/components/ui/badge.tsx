import { clsx } from "clsx";

const tones = {
  neutral: "bg-[var(--sidebar)] text-[var(--muted)]",
  accent: "bg-[var(--accent-soft)] text-[var(--accent)]",
  success: "bg-[var(--success-soft)] text-[var(--success-text)]",
  emerald: "bg-[var(--success-soft)] text-[var(--success-text)]",
  amber: "bg-amber-50 text-amber-900 border border-amber-200/80",
  violet: "bg-violet-50 text-violet-800 border border-violet-200/80",
  rose: "bg-rose-50 text-rose-800 border border-rose-200/80",
  sky: "bg-sky-50 text-sky-900 border border-sky-200/80",
  cyan: "bg-cyan-50 text-cyan-900 border border-cyan-200/80",
  orange: "bg-orange-50 text-orange-900 border border-orange-200/80",
} as const;

export function Badge({
  children,
  tone = "neutral",
  className,
}: {
  children: React.ReactNode;
  tone?: keyof typeof tones;
  className?: string;
}) {
  return (
    <span
      className={clsx(
        "inline-flex items-center rounded-lg px-2 py-0.5 text-xs font-medium capitalize",
        tones[tone],
        className,
      )}
    >
      {children}
    </span>
  );
}
