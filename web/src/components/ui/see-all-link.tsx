import { clsx } from "clsx";
import Link from "next/link";

export function SeeAllLink({
  href,
  children = "See All",
  className,
}: {
  href: string;
  children?: React.ReactNode;
  className?: string;
}) {
  return (
    <Link href={href} className={clsx("link-accent text-xs", className)}>
      {children}
    </Link>
  );
}
