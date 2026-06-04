"use client";

import { useRouter, useParams } from "next/navigation";
import { useState } from "react";
import Link from "next/link";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { gatewayJson } from "@/lib/client-fetch";

export default function WalkInRegisterPage() {
  const router = useRouter();
  const { hospitalId } = useParams<{ hospitalId: string }>();
  const [loading, setLoading] = useState(false);
  const [err, setErr] = useState<string | null>(null);
  const [displayName, setDisplayName] = useState("");
  const [phone, setPhone] = useState("");
  const [email, setEmail] = useState("");
  const [dob, setDob] = useState("");
  const [gender, setGender] = useState("male");
  const [city, setCity] = useState("");
  const [state, setState] = useState("");
  const [country, setCountry] = useState("IN");

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setErr(null);
    setLoading(true);
    try {
      const j = await gatewayJson<{ id: string }>(
        `v1/hospitals/${hospitalId}/patients/register`,
        {
          method: "POST",
          body: JSON.stringify({
            display_name: displayName,
            phone,
            contact_email: email.trim() || undefined,
            date_of_birth: dob || undefined,
            gender,
            city_name: city || undefined,
            state_name: state || undefined,
            country_name: country || undefined,
          }),
        },
      );
      router.push(`/app/hospitals/${hospitalId}/patients/${j.id}`);
    } catch (e: unknown) {
      setErr(e instanceof Error ? e.message : "Failed");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="mx-auto max-w-lg space-y-6">
      <div>
        <Link
          href={`/app/hospitals/${hospitalId}/patients`}
          className="link-accent text-sm"
        >
          ← Patients
        </Link>
        <h1 className="mt-2 text-xl font-semibold text-zinc-900">
          Walk-in registration
        </h1>
        <p className="mt-1 text-sm text-zinc-500">
          Creates a patient record at this hospital (staff role on API).
        </p>
      </div>
      <form onSubmit={submit} className="space-y-4 rounded-xl border border-zinc-200/90 bg-white/90 p-6">
        <Field label="Display name" required>
          <Input value={displayName} onChange={(e) => setDisplayName(e.target.value)} required />
        </Field>
        <Field label="Phone">
          <Input value={phone} onChange={(e) => setPhone(e.target.value)} />
        </Field>
        <Field label="Email (optional)">
          <Input
            type="email"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            placeholder="for reminders and search"
            autoComplete="email"
          />
        </Field>
        <Field label="Date of birth (YYYY-MM-DD)">
          <Input value={dob} onChange={(e) => setDob(e.target.value)} placeholder="1990-01-15" />
        </Field>
        <Field label="Gender">
          <select
            value={gender}
            onChange={(e) => setGender(e.target.value)}
            className="w-full rounded-lg border border-zinc-200 bg-white px-3 py-2.5 text-sm"
          >
            <option value="unknown">Unknown</option>
            <option value="male">Male</option>
            <option value="female">Female</option>
            <option value="other">Other</option>
          </select>
        </Field>
        <Field label="City">
          <Input value={city} onChange={(e) => setCity(e.target.value)} />
        </Field>
        <Field label="State / region">
          <Input value={state} onChange={(e) => setState(e.target.value)} />
        </Field>
        <Field label="Country">
          <Input value={country} onChange={(e) => setCountry(e.target.value)} />
        </Field>
        {err && (
          <p className="rounded-lg border border-red-200 bg-red-50 px-3 py-2 text-xs text-red-800">
            {err}
          </p>
        )}
        <Button type="submit" disabled={loading} className="w-full">
          {loading ? "Saving…" : "Create patient"}
        </Button>
      </form>
    </div>
  );
}

function Field({
  label,
  children,
  required,
}: {
  label: string;
  children: React.ReactNode;
  required?: boolean;
}) {
  return (
    <div>
      <label className="mb-1 block text-xs font-medium text-zinc-600">
        {label}
        {required ? " *" : ""}
      </label>
      {children}
    </div>
  );
}
