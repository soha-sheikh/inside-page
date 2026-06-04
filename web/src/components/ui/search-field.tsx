import { clsx } from "clsx";

type Props = Omit<React.InputHTMLAttributes<HTMLInputElement>, "type"> & {
  label?: string;
};

export function SearchField({ label, className, id, ...props }: Props) {
  const sid = id ?? "search";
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
      <div className="relative">
        <span className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-[var(--muted)]">
          <svg
            className="h-4 w-4"
            fill="none"
            viewBox="0 0 24 24"
            stroke="currentColor"
            strokeWidth={2}
            aria-hidden
          >
            <path
              strokeLinecap="round"
              strokeLinejoin="round"
              d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"
            />
          </svg>
        </span>
        <input
          id={sid}
          type="search"
          autoComplete="off"
          className="input-field py-2.5 pl-10"
          {...props}
        />
      </div>
    </div>
  );
}
