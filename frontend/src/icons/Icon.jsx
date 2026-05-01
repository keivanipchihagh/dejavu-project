/**
 * Base SVG wrapper. Every icon shares stroke weight, linecap, linejoin,
 * and currentColor so they harmonize visually across the app.
 */
export default function Icon({
  size = 16,
  strokeWidth = 1.6,
  children,
  viewBox = '0 0 24 24',
  ...props
}) {
  return (
    <svg
      xmlns="http://www.w3.org/2000/svg"
      width={size}
      height={size}
      viewBox={viewBox}
      fill="none"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      {...props}
    >
      {children}
    </svg>
  );
}
