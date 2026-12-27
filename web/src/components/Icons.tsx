import type React from 'react'

/** Inline Dep-Tree brand mark derived from docs/dep-tree.svg */
export const DepTreeLogo = ({
  className = 'w-5 h-5',
  style,
}: {
  className?: string
  style?: React.CSSProperties
}) => (
  <svg viewBox="0 0 12.7 12.7" fill="none" className={className} style={style} aria-hidden="true">
    <path
      fill="currentColor"
      d="M 0,0.20030896 V 11.253324 A 1.4466758,1.4466758 45 0 0 1.4466758,12.7 l 10.9639892,0 a 0.09840923,0.09840923 108.78429 0 0 0.06,-0.176411 L 9.4544685,10.203438 a 0.12055076,0.12055076 153.78429 0 0 -0.1940518,0.09555 v 0.548928 H 2.2527012 A 0.40061792,0.40061792 45 0 1 1.8520833,10.447299 V 6.8791667 H 7.1412547 A 0.0908393,0.0908393 108.7843 0 0 7.1966404,6.716326 L 4.1628018,4.3826039 A 0.12055075,0.12055075 153.7843 0 0 3.96875,4.4781554 V 5.0270833 H 2.1191619 A 0.26707861,0.26707861 45 0 1 1.8520833,4.7600047 V 0.17805241 A 0.17805241,0.17805241 45 0 1 1.6740309,0 H 0.20030896 A 0.20030896,0.20030896 135 0 0 0,0.20030896 Z"
    />
  </svg>
)

const FILE_BADGE_MAP: Record<string, string> = {
  go: 'GO',
  ts: 'TS',
  tsx: 'TX',
  'd.ts': 'DT',
  js: 'JS',
  cjs: 'JS',
  mjs: 'JS',
  jsx: 'JX',
  py: 'PY',
  pyi: 'PY',
  pyx: 'PY',
  rs: 'RS',
}

export function FileTypeBadge({ fileName, color }: { fileName: string; color: string }) {
  const lower = fileName.toLowerCase()
  const key = lower.endsWith('.d.ts') ? 'd.ts' : (lower.split('.').pop() ?? '')
  const label = FILE_BADGE_MAP[key]

  if (!label) {
    return (
      <span
        className="inline-block w-2 h-2 rounded-full shrink-0"
        style={{ backgroundColor: color, boxShadow: `0 0 6px ${color}` }}
        aria-hidden="true"
      />
    )
  }

  return (
    <span
      className="inline-flex items-center justify-center w-[18px] h-[14px] rounded-[3px] text-[8px] font-mono font-bold tracking-tight shrink-0 leading-none border"
      style={{
        color,
        borderColor: `color-mix(in srgb, ${color} 40%, transparent)`,
        backgroundColor: `color-mix(in srgb, ${color} 14%, transparent)`,
      }}
      aria-hidden="true"
    >
      {label}
    </span>
  )
}
