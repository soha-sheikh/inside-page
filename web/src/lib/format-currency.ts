/** Display integer minor units (cents/paise) as currency. Default INR for Indian hospital context. */
export function formatMinorUnits(
  minor: number,
  currency: string = "INR",
  locale: string = "en-IN",
) {
  return new Intl.NumberFormat(locale, {
    style: "currency",
    currency,
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(minor / 100);
}
