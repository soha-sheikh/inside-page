import { Suspense } from "react";
import { HospitalsClient } from "./hospitals-client";

export default function HospitalsPage() {
  return (
    <Suspense
      fallback={<p className="text-sm text-zinc-500">Loading hospitals…</p>}
    >
      <HospitalsClient />
    </Suspense>
  );
}
