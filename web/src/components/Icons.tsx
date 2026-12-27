import type React from 'react'

interface IconProps {
  className?: string
  style?: React.CSSProperties
}

function SvgIcon({
  className = 'w-4 h-4',
  strokeWidth = 1.8,
  style,
  children,
}: IconProps & { strokeWidth?: number; children: React.ReactNode }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={strokeWidth}
      strokeLinecap="round"
      strokeLinejoin="round"
      className={className}
      style={style}
      aria-hidden="true"
    >
      {children}
    </svg>
  )
}

/** Inline Dep-Tree brand mark derived from docs/dep-tree.svg */
export const DepTreeLogo = ({ className = 'w-5 h-5', style }: IconProps) => (
  <svg viewBox="0 0 12.7 12.7" fill="none" className={className} style={style} aria-hidden="true">
    <path
      fill="currentColor"
      d="M 0,0.20030896 V 11.253324 A 1.4466758,1.4466758 45 0 0 1.4466758,12.7 l 10.9639892,0 a 0.09840923,0.09840923 108.78429 0 0 0.06,-0.176411 L 9.4544685,10.203438 a 0.12055076,0.12055076 153.78429 0 0 -0.1940518,0.09555 v 0.548928 H 2.2527012 A 0.40061792,0.40061792 45 0 1 1.8520833,10.447299 V 6.8791667 H 7.1412547 A 0.0908393,0.0908393 108.7843 0 0 7.1966404,6.716326 L 4.1628018,4.3826039 A 0.12055075,0.12055075 153.7843 0 0 3.96875,4.4781554 V 5.0270833 H 2.1191619 A 0.26707861,0.26707861 45 0 1 1.8520833,4.7600047 V 0.17805241 A 0.17805241,0.17805241 45 0 1 1.6740309,0 H 0.20030896 A 0.20030896,0.20030896 135 0 0 0,0.20030896 Z"
    />
  </svg>
)

export const SearchIcon = (p: IconProps) => (
  <SvgIcon strokeWidth={2} {...p}>
    <circle cx="11" cy="11" r="8" />
    <path d="m21 21-4.3-4.3" />
  </SvgIcon>
)
export const XIcon = (p: IconProps) => (
  <SvgIcon strokeWidth={2} {...p}>
    <path d="M18 6 6 18" />
    <path d="m6 6 12 12" />
  </SvgIcon>
)
export const PanelLeftIcon = (p: IconProps) => (
  <SvgIcon {...p}>
    <rect width="18" height="18" x="3" y="3" rx="2" />
    <path d="M9 3v18" />
  </SvgIcon>
)
export const ChevronRightIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className} strokeWidth={2.2}>
    <path d="m9 18 6-6-6-6" />
  </SvgIcon>
)
export const ChevronDownIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className} strokeWidth={2.2}>
    <path d="m6 9 6 6 6-6" />
  </SvgIcon>
)
export const FolderIcon = ({ className = 'w-3.5 h-3.5', style }: IconProps) => (
  <svg
    viewBox="0 0 24 24"
    fill="currentColor"
    className={className}
    style={style}
    aria-hidden="true"
  >
    <path d="M3 6a2 2 0 0 1 2-2h4.172a2 2 0 0 1 1.414.586l1.828 1.828A2 2 0 0 0 13.828 7H19a2 2 0 0 1 2 2v9a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V6Z" />
  </svg>
)
export const FolderOpenIcon = ({ className = 'w-3.5 h-3.5', style }: IconProps) => (
  <SvgIcon className={className} style={style}>
    <path d="m6 14 1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2" />
  </SvgIcon>
)
export const MaximizeIcon = (p: IconProps) => (
  <SvgIcon {...p}>
    <path d="M8 3H5a2 2 0 0 0-2 2v3" />
    <path d="M21 8V5a2 2 0 0 0-2-2h-3" />
    <path d="M3 16v3a2 2 0 0 0 2 2h3" />
    <path d="M16 21h3a2 2 0 0 0 2-2v-3" />
  </SvgIcon>
)
export const CycleIcon = (p: IconProps) => (
  <SvgIcon {...p}>
    <path d="M21 12a9 9 0 0 0-9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" />
    <path d="M3 3v5h5" />
    <path d="M3 12a9 9 0 0 0 9 9 9.75 9.75 0 0 0 6.74-2.74L21 16" />
    <path d="M16 16h5v5" />
  </SvgIcon>
)
export const TagIcon = (p: IconProps) => (
  <SvgIcon {...p}>
    <path d="M12.586 2.586A2 2 0 0 0 11.172 2H4a2 2 0 0 0-2 2v7.172a2 2 0 0 0 .586 1.414l8.704 8.704a2.426 2.426 0 0 0 3.42 0l6.58-6.58a2.426 2.426 0 0 0 0-3.42z" />
    <circle cx="7.5" cy="7.5" r=".5" fill="currentColor" />
  </SvgIcon>
)
export const SlidersIcon = (p: IconProps) => (
  <SvgIcon {...p}>
    <line x1="21" x2="14" y1="4" y2="4" />
    <line x1="10" x2="3" y1="4" y2="4" />
    <line x1="21" x2="12" y1="12" y2="12" />
    <line x1="8" x2="3" y1="12" y2="12" />
    <line x1="21" x2="16" y1="20" y2="20" />
    <line x1="12" x2="3" y1="20" y2="20" />
    <line x1="14" x2="14" y1="2" y2="6" />
    <line x1="8" x2="8" y1="10" y2="14" />
    <line x1="16" x2="16" y1="18" y2="22" />
  </SvgIcon>
)
export const HelpCircleIcon = (p: IconProps) => (
  <SvgIcon {...p}>
    <circle cx="12" cy="12" r="10" />
    <path d="M9.09 9a3 3 0 0 1 5.83 1c0 2-3 3-3 3" />
    <path d="M12 17h.01" />
  </SvgIcon>
)
export const EyeIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className}>
    <path d="M2.062 12.348a1 1 0 0 1 0-.696 10.75 10.75 0 0 1 19.876 0 1 1 0 0 1 0 .696 10.75 10.75 0 0 1-19.876 0" />
    <circle cx="12" cy="12" r="3" />
  </SvgIcon>
)
export const EyeOffIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className}>
    <path d="M10.733 5.076a10.744 10.744 0 0 1 11.205 6.575 1 1 0 0 1 0 .696 10.747 10.747 0 0 1-1.444 2.49" />
    <path d="M14.084 14.158a3 3 0 0 1-4.242-4.242" />
    <path d="M17.479 17.499a10.75 10.75 0 0 1-15.417-5.151 1 1 0 0 1 0-.696 10.75 10.75 0 0 1 4.446-5.143" />
    <path d="m2 2 20 20" />
  </SvgIcon>
)
export const FocusTargetIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className}>
    <circle cx="12" cy="12" r="3" />
    <path d="M12 2v3" />
    <path d="M12 19v3" />
    <path d="M2 12h3" />
    <path d="M19 12h3" />
  </SvgIcon>
)
export const RotateCcwIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className}>
    <path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8" />
    <path d="M3 3v5h5" />
  </SvgIcon>
)
export const SparklesIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className}>
    <path d="M9.937 15.5A2 2 0 0 0 8.5 14.063l-6.135-1.582a.5.5 0 0 1 0-.962L8.5 9.936A2 2 0 0 0 9.937 8.5l1.582-6.135a.5.5 0 0 1 .963 0L14.063 8.5A2 2 0 0 0 15.5 9.937l6.135 1.581a.5.5 0 0 1 0 .964L15.5 14.063a2 2 0 0 0-1.437 1.437l-1.582 6.135a.5.5 0 0 1-.963 0z" />
  </SvgIcon>
)
export const UploadCloudIcon = ({ className = 'w-8 h-8' }: IconProps) => (
  <SvgIcon className={className} strokeWidth={1.6}>
    <path d="M4 14.899A7 7 0 1 1 15.71 8h1.79a4.5 4.5 0 0 1 2.5 8.242" />
    <path d="M12 12v9" />
    <path d="m16 16-4-4-4 4" />
  </SvgIcon>
)
export const ArrowUpRightIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className} strokeWidth={2}>
    <path d="M7 7h10v10" />
    <path d="M7 17 17 7" />
  </SvgIcon>
)
export const ArrowDownLeftIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className} strokeWidth={2}>
    <path d="M17 7 7 17" />
    <path d="M17 17H7V7" />
  </SvgIcon>
)
export const ChevronsUpDownIcon = ({ className = 'w-3.5 h-3.5' }: IconProps) => (
  <SvgIcon className={className} strokeWidth={2}>
    <path d="m7 15 5 5 5-5" />
    <path d="m7 9 5-5 5 5" />
  </SvgIcon>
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
