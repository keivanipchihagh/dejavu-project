/**
 * Déjàvu mark — two stacked, phase-offset chevrons. The lower chevron is
 * the "echo" of the upper one (the déjà), evoking recurring patterns —
 * the core idea of the product. Negative space hints at a "DV" monogram.
 *
 * Drawn on a 32 grid; reads cleanly at 16–32px.
 */
export default function Logo({ size = 22, accent = 'var(--c-accent)' }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 32 32"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-label="Déjàvu logo"
    >
      {/* upper peak — bold, the present */}
      <path
        d="M5 14 L13 6 L19 12"
        stroke={accent}
        strokeWidth="2.6"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
      {/* lower peak — softer, the echo */}
      <path
        d="M13 26 L21 18 L27 24"
        stroke={accent}
        strokeWidth="2.6"
        strokeLinecap="round"
        strokeLinejoin="round"
        opacity="0.45"
      />
    </svg>
  );
}
