import { clsx } from "clsx";
import type { ButtonHTMLAttributes } from "react";

type Props = ButtonHTMLAttributes<HTMLButtonElement> & {
  variant?: "primary" | "secondary" | "outline" | "ghost" | "danger";
};

export function Button({
  className,
  variant = "primary",
  disabled,
  type = "button",
  ...props
}: Props) {
  const base =
    "inline-flex items-center justify-center gap-2 rounded-xl px-4 py-2.5 text-sm font-medium transition focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[var(--accent)]/60 disabled:pointer-events-none disabled:opacity-40";
  const styles = {
    primary:
      "bg-[var(--accent)] text-white shadow-[var(--shadow-card)] hover:bg-[var(--accent-hover)]",
    secondary:
      "border border-[var(--line)] bg-[var(--surface-elevated)] text-[var(--ink)] shadow-[var(--shadow-card)] hover:bg-[var(--sidebar)]",
    outline:
      "border border-[var(--accent)] bg-transparent text-[var(--accent)] hover:bg-[var(--accent-soft)]",
    ghost:
      "text-[var(--muted)] hover:bg-[var(--accent-soft)] hover:text-[var(--ink)]",
    danger: "bg-red-600 text-white hover:bg-red-700",
  }[variant];
  return (
    <button
      type={type}
      className={clsx(base, styles, className)}
      disabled={disabled}
      {...props}
    />
  );
}
