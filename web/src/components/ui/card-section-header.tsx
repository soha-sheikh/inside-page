import { clsx } from "clsx";
import { SeeAllLink } from "@/components/ui/see-all-link";

export function CardSectionHeader({
  title,
  seeAllHref,
  seeAllLabel = "See All",
  action,
  className,
}: {
  title: string;
  seeAllHref?: string;
  seeAllLabel?: string;
  action?: React.ReactNode;
  className?: string;
}) {
  return (
    <div
      className={clsx(
        "flex items-center justify-between gap-3",
        className,
      )}
    >
      <h3 className="text-sm font-semibold text-[var(--ink)]">{title}</h3>
      {action ??
        (seeAllHref ? (
          <SeeAllLink href={seeAllHref}>{seeAllLabel}</SeeAllLink>
        ) : null)}
    </div>
  );
}
