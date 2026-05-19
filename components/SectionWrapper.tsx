import React from "react";

interface SectionWrapperProps {
  id: string;
  className?: string;
  children: React.ReactNode;
}

export default function SectionWrapper({ id, className, children }: SectionWrapperProps) {
  return (
    <section
      id={id}
      className={`w-full flex flex-col items-center justify-center ${className || ""}`}
    >
      {children}
    </section>
  );
}