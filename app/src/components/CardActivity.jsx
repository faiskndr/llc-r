import './CardActivity.css'

const VARIANT_ICONS = {
  live: (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <rect x="3" y="5" width="15" height="13" rx="1" />
      <path d="m18 9 3-2v9l-3-2" />
      <path d="m9 9 5 3-5 3z" fill="currentColor" />
    </svg>
  ),
  learning: (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
      <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2z" />
    </svg>
  ),
  evaluation: (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    >
      <rect x="5" y="4" width="14" height="17" rx="2" />
      <path d="M9 2v4M15 2v4M9 12l2 2 4-4" />
    </svg>
  ),
}

function CardActivity({
  variant = 'live',
  category = 'Bahasa Inggris Komunikasi Terapan',
  title = 'Sesi Live: Praktik Percakapan Tatap Muka',
  description = 'Jam 14:00 WIB • Sesi Interaktif Wajib',
  href = '#',
  icon,
  onClick,
}) {
  const resolvedIcon = icon ?? VARIANT_ICONS[variant] ?? VARIANT_ICONS.live

  return (
    <a
      href={href}
      className="activity-card"
      onClick={(event) => {
        if (href === '#') event.preventDefault()
        if (onClick) onClick(event)
      }}
    >
      <div className={`activity-icon ${variant}`}>{resolvedIcon}</div>

      <div className="activity-content">
        <div className="activity-category">{category}</div>
        <div className="activity-title">{title}</div>
        <div className="activity-description">{description}</div>
      </div>
    </a>
  )
}

export default CardActivity
