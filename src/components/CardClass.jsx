import './CardClass.css'

function CardClass({
  status = 'Sedang Berlangsung',
  meetingStatus = 'Sesi Tatap Muka Aktif',
  title = 'Bahasa Inggris Komunikasi Terapan',
  instructor = 'Dr. Danang Wijaya, M.Hum.',
  materialsCount = 12,
  completedMaterials = 9,
  quizzesCount = 4,
  sessionBadge = 'Tatap Muka Aktif',
  progressPercent,
  progressLabel,
  actionLabel = 'Masuk Kelas',
  actionHref = '#',
  onActionClick,
}) {
  const calculatedPercent =
    progressPercent ??
    (materialsCount > 0
      ? Math.round((completedMaterials / materialsCount) * 100)
      : 0)
  const clampedPercent = Math.min(100, Math.max(0, calculatedPercent))

  const resolvedProgressLabel =
    progressLabel ??
    `Progres Kelas (${completedMaterials} dari ${materialsCount} materi selesai)`

  return (
    <article className="course-card">
      {/* Header */}
      <div className="course-header">
        <span className="course-status">{status}</span>

        <div className="course-meeting-status">
          <svg viewBox="0 0 24 24">
            <path d="M3 5H21V19H3Z" />
            <path d="M7 9C10 9 13 12 13 15" />
            <path d="M7 12C9 12 10 13 10 15" />
            <circle cx="7" cy="15" r="1" />
            <path d="M16 9L19 12L16 15" />
          </svg>

          <span>{meetingStatus}</span>
        </div>
      </div>

      {/* Course Information */}
      <div className="course-information">
        <h2 className="course-title">{title}</h2>

        <div className="course-instructor">
          <svg viewBox="0 0 24 24">
            <circle cx="12" cy="7" r="4" />
            <path d="M3 21V19C3 15.5 7 14 12 14C17 14 21 15.5 21 19V21H3Z" />
          </svg>

          <span>{instructor}</span>
        </div>
      </div>

      {/* Course Statistics */}
      <div className="course-statistics">
        <div className="course-stat-item">
          <svg viewBox="0 0 24 24">
            <path d="M6 3H14L20 9V21H6V3Z" />
            <path d="M14 3V9H20" />
            <path d="M9 14H17M9 17H17" />
          </svg>

          <span>{materialsCount} Materi</span>
        </div>

        <span className="stat-separator">•</span>

        <div className="course-stat-item">
          <svg viewBox="0 0 24 24">
            <rect x="5" y="5" width="14" height="17" rx="1" />
            <path d="M9 3V7M15 3V7M8 11H16M8 15H16" />
          </svg>

          <span>{quizzesCount} Kuis</span>
        </div>

        <span className="stat-separator">•</span>

        <div className="course-stat-item">
          <svg viewBox="0 0 24 24">
            <rect x="3" y="5" width="14" height="14" rx="1" />
            <path d="M17 10L22 7V17L17 14" />
          </svg>

          <span>{sessionBadge}</span>
        </div>
      </div>

      {/* Course Progress */}
      <div className="course-progress">
        <div className="progress-information">
          <span>{resolvedProgressLabel}</span>

          <strong>{clampedPercent}%</strong>
        </div>

        <div
          className="progress-track"
          role="progressbar"
          aria-label="Progres kelas"
          aria-valuenow={clampedPercent}
          aria-valuemin={0}
          aria-valuemax={100}
        >
          <div
            className="progress-fill"
            style={{ width: `${clampedPercent}%` }}
          />
        </div>
      </div>

      {/* Action Button */}
      <a
        href={actionHref}
        className="course-action"
        onClick={(event) => {
          if (actionHref === '#') event.preventDefault()
          if (onActionClick) onActionClick(event)
        }}
      >
        <span>{actionLabel}</span>

        <svg viewBox="0 0 24 24">
          <path d="M5 12H19" />
          <path d="M12 5L19 12L12 19" />
        </svg>
      </a>
    </article>
  )
}

export default CardClass
