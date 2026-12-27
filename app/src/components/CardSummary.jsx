import './CardSummary.css'

const DEFAULT_ICON = (
  <svg
    viewBox="0 0 48 48"
    fill="none"
    stroke="currentColor"
    strokeWidth="3.5"
    strokeLinecap="round"
    strokeLinejoin="round"
  >
    <path d="M3 16L24 5L45 16L24 27L3 16Z" />
    <path d="M10 20V32L24 40L38 32V20" />
    <path d="M45 16V30" />
  </svg>
)

function CardSummary({
  label = 'Untitled Label',
  value = '2 Kelas Terdaftar',
  icon = DEFAULT_ICON,
}) {
  return (
    <div className="active-class-card">
      <div className="active-class-icon">{icon}</div>

      <div className="active-class-info">
        <span className="active-class-label">{label}</span>
        <h3 className="active-class-count">{value}</h3>
      </div>
    </div>
  )
}

export default CardSummary
