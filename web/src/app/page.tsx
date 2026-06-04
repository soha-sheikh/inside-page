import Link from "next/link";

export default function HomePage() {
  return (
    <div className="mx-auto flex min-h-screen max-w-4xl flex-col px-6 pb-20 pt-24 sm:px-10 sm:pt-32">
      <header className="mb-16 max-w-2xl space-y-6">
        <p className="text-xs font-medium uppercase tracking-[0.22em] text-[var(--muted)]">
          Private preview
        </p>
        <h1 className="text-4xl font-semibold leading-[1.1] tracking-tight text-[var(--ink)] sm:text-5xl">
          One operating layer for multi-site care delivery.
        </h1>
        <p className="text-lg leading-relaxed text-[var(--muted)]">
          Patient access, clinical progression, diagnostics, and revenue —
          composed for leadership review without operational noise.
        </p>
        <div className="flex flex-wrap gap-3 pt-2">
          <Link
            href="/login"
            className="inline-flex items-center rounded-xl bg-[var(--accent)] px-6 py-3 text-sm font-medium text-white shadow-[var(--shadow-card)] transition hover:bg-[var(--accent-hover)]"
          >
            Enter console
          </Link>
        </div>
      </header>

      <section className="grid gap-10 border-t border-[var(--line)] pt-14 sm:grid-cols-3">
        {[
          {
            t: "Network",
            d: "Health systems and facilities in a single hierarchy.",
          },
          {
            t: "Clinical & labs",
            d: "Encounters and diagnostics with clear accountability.",
          },
          {
            t: "Revenue",
            d: "Invoices and settlement aligned to the care episode.",
          },
        ].map((x) => (
          <div key={x.t}>
            <h2 className="text-sm font-semibold text-[var(--ink)]">
              {x.t}
            </h2>
            <p className="mt-2 text-sm leading-relaxed text-[var(--muted)]">
              {x.d}
            </p>
          </div>
        ))}
      </section>

      <section className="mt-20 rounded-xl border border-[var(--line)] bg-[var(--surface-elevated)] px-6 py-8 shadow-[var(--shadow-panel)] sm:px-10">
        <p className="text-center text-[0.65rem] font-semibold uppercase tracking-[0.2em] text-[var(--muted)]">
          Enterprise posture
        </p>
        <ul className="mt-6 grid gap-6 text-sm text-[var(--muted)] sm:grid-cols-3">
          <li>
            <p className="font-medium text-[var(--ink)]">
              Tenant isolation
            </p>
            <p className="mt-2 leading-relaxed">
              Every request is scoped by organisation slug and audited identity.
            </p>
          </li>
          <li>
            <p className="font-medium text-[var(--ink)]">
              Role-aware surface
            </p>
            <p className="mt-2 leading-relaxed">
              Clinical, revenue, and directory experiences adapt to operator role.
            </p>
          </li>
          <li>
            <p className="font-medium text-[var(--ink)]">
              Operational depth
            </p>
            <p className="mt-2 leading-relaxed">
              Searchable master index, encounters, labs, and settlement in one
              stack.
            </p>
          </li>
        </ul>
      </section>

      <footer className="mt-auto pt-16 text-center text-xs text-[var(--muted)]">
        Confidential demonstration · authorised access only
      </footer>
    </div>
  );
}
