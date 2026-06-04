import { clsx } from "clsx";
import type { SelectHTMLAttributes } from "react";

type Option = { value: string; label: string };

type Props = Omit<SelectHTMLAttributes<HTMLSelectElement>, "children"> & {
  label?: string;
  hint?: string;
  options: Option[];
  placeholder?: string;
  /** When false, the blank first option is omitted (for required enums). @default true */
  showBlankOption?: boolean;
};

export function SelectField({
  label = "",
  hint,
  options,
  placeholder = "Select…",
  showBlankOption = true,
  className,
  id,
  ...props
}: Props) {
  const sid = id ?? (label ? label.replace(/\s+/g, "-").toLowerCase() : "select");
  return (
    <div className={clsx("min-w-0", className)}>
      {label ? (
        <label
          htmlFor={sid}
          className="mb-1.5 block text-xs font-medium text-[var(--muted)]"
        >
          {label}
        </label>
      ) : null}
      <select
        id={sid}
        className="input-field max-w-full appearance-none bg-[length:1rem] bg-[right_0.65rem_center] bg-no-repeat pr-9"
        style={{
          backgroundImage: `url("data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' fill='none' viewBox='0 0 24 24' stroke='%236b7280'%3E%3Cpath stroke-linecap='round' stroke-linejoin='round' stroke-width='2' d='M19 9l-7 7-7-7'/%3E%3C/svg%3E")`,
        }}
        {...props}
      >
        {showBlankOption ? (
          <option value="">{placeholder}</option>
        ) : null}
        {options.map((o) => (
          <option key={o.value} value={o.value}>
            {o.label}
          </option>
        ))}
      </select>
      {hint ? (
        <p className="mt-1 text-xs text-[var(--muted)]">{hint}</p>
      ) : null}
    </div>
  );
}
