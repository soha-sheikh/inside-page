"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useMemo,
  useState,
} from "react";
import { usePathname } from "next/navigation";
import { gatewayJson } from "@/lib/client-fetch";

const STORAGE_KEY = "ipd.workspace.v1";

export type WorkspaceSnapshot = {
  chainId: string | null;
  hospitalId: string | null;
  chainName?: string;
  hospitalName?: string;
};

type Ctx = WorkspaceSnapshot & {
  setChain: (id: string | null, name?: string) => void;
  setHospital: (id: string | null, name?: string) => void;
  clearHospital: () => void;
};

const WorkspaceContext = createContext<Ctx | null>(null);

function readStored(): WorkspaceSnapshot {
  if (typeof window === "undefined") {
    return { chainId: null, hospitalId: null };
  }
  try {
    const raw = sessionStorage.getItem(STORAGE_KEY);
    if (!raw) return { chainId: null, hospitalId: null };
    const j = JSON.parse(raw) as WorkspaceSnapshot;
    return {
      chainId: j.chainId ?? null,
      hospitalId: j.hospitalId ?? null,
      chainName: j.chainName,
      hospitalName: j.hospitalName,
    };
  } catch {
    return { chainId: null, hospitalId: null };
  }
}

function writeStored(s: WorkspaceSnapshot) {
  try {
    sessionStorage.setItem(STORAGE_KEY, JSON.stringify(s));
  } catch {
    /* private mode */
  }
}

type Bundle = {
  hospital: { id: string; name: string; code: string };
  chain: { id: string; name: string };
};

export function WorkspaceProvider({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const [chainId, setChainIdState] = useState<string | null>(null);
  const [hospitalId, setHospitalIdState] = useState<string | null>(null);
  const [chainName, setChainName] = useState<string | undefined>();
  const [hospitalName, setHospitalName] = useState<string | undefined>();

  useEffect(() => {
    const s = readStored();
    setChainIdState(s.chainId);
    setHospitalIdState(s.hospitalId);
    setChainName(s.chainName);
    setHospitalName(s.hospitalName);
  }, []);

  useEffect(() => {
    const m = pathname.match(/\/app\/hospitals\/([0-9a-f-]{36})/i);
    if (!m?.[1]) return;
    const hid = m[1];
    let cancelled = false;
    (async () => {
      try {
        const b = await gatewayJson<Bundle>(`v1/hospitals/${hid}`);
        if (cancelled) return;
        setChainIdState(b.chain.id);
        setChainName(b.chain.name);
        setHospitalIdState(b.hospital.id);
        setHospitalName(b.hospital.name);
        writeStored({
          chainId: b.chain.id,
          chainName: b.chain.name,
          hospitalId: b.hospital.id,
          hospitalName: b.hospital.name,
        });
      } catch {
        /* ignore */
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [pathname]);

  const persist = useCallback((next: WorkspaceSnapshot) => {
    writeStored(next);
  }, []);

  const setChain = useCallback(
    (id: string | null, name?: string) => {
      setChainIdState(id);
      setChainName(name);
      setHospitalIdState(null);
      setHospitalName(undefined);
      persist({
        chainId: id,
        chainName: name,
        hospitalId: null,
        hospitalName: undefined,
      });
    },
    [persist],
  );

  const setHospital = useCallback(
    (id: string | null, name?: string) => {
      setHospitalIdState(id);
      setHospitalName(name);
      persist({
        chainId,
        chainName,
        hospitalId: id,
        hospitalName: name,
      });
    },
    [persist, chainId, chainName],
  );

  const clearHospital = useCallback(() => {
    setHospitalIdState(null);
    setHospitalName(undefined);
    persist({
      chainId,
      chainName,
      hospitalId: null,
      hospitalName: undefined,
    });
  }, [persist, chainId, chainName]);

  const value = useMemo(
    () =>
      ({
        chainId,
        hospitalId,
        chainName,
        hospitalName,
        setChain,
        setHospital,
        clearHospital,
      }) satisfies Ctx,
    [
      chainId,
      hospitalId,
      chainName,
      hospitalName,
      setChain,
      setHospital,
      clearHospital,
    ],
  );

  return (
    <WorkspaceContext.Provider value={value}>
      {children}
    </WorkspaceContext.Provider>
  );
}

export function useWorkspace() {
  const v = useContext(WorkspaceContext);
  if (!v) throw new Error("useWorkspace must be used inside WorkspaceProvider");
  return v;
}
