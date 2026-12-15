import './CardUpcomingClass.css'

const DEFAULT_TODAY_DATA = {
  liveBadge: 'Hari Ini • 14:00 - 15:30 WIB',
  meetingInfo: 'Zoom Meeting (Ruang Kelas 02 • Tautan Aktif)',
  category: 'BAHASA INGGRIS KOMUNIKASI TERAPAN',
  title: 'Praktik Percakapan: Memesan Makanan & Reservasi Restoran',
  instructorInitials: 'BS',
  instructorName: 'Bima Satria, M.Pd',
  instructorRole: 'Instruktur Pengajar',
  dateLabel: 'Senin, 24 Maret 2025',
  timeLabel: '14.00 - 15.30 WIB',
  detailLabel: 'Lihat Detail Sesi',
  detailHref: '#',
  joinLabel: 'Masuk Ruang Kelas',
  joinHref: '#',
}

const DEFAULT_UPCOMING_DATA = {
  category: 'KORESPONDENSI EMAIL & DOKUMEN BISNIS',
  status: 'Tersedia',
  title: 'Struktur Penulisan Surat Penawaran Resmi',
  instructorName: 'Sarah Danastri, S.Hum.',
  scheduleLabel: 'Rabu, 26 Maret 2025 • 10:00 - 11:30 WIB',
  reminderLabel: 'Atur Pengingat',
  reminderHref: '#',
}

function getInitials(name) {
  if (!name) return ''
  return name
    .split(',')[0]
    .trim()
    .split(/\s+/)
    .slice(0, 2)
    .map((word) => word[0]?.toUpperCase() ?? '')
    .join('')
}

function CardUpcomingClass({
  isStartToday = false,
  category,
  title,
  instructorName,
  instructorRole,
  instructorInitials,
  // Props khusus kartu Live Class (isStartToday = true)
  liveBadge,
  meetingInfo,
  dateLabel,
  timeLabel,
  detailLabel,
  detailHref,
  joinLabel,
  joinHref,
  onDetailClick,
  onJoinClick,
  // Props khusus kartu Upcoming Class (isStartToday = false)
  status,
  scheduleLabel,
  reminderLabel,
  reminderHref,
  onReminderClick,
}) {
  const isToday = isStartToday === true || isStartToday === 'true'

  if (isToday) {
    const resolvedInstructorName =
      instructorName ?? DEFAULT_TODAY_DATA.instructorName
    const resolvedInitials =
      instructorInitials ??
      (instructorName
        ? getInitials(instructorName)
        : DEFAULT_TODAY_DATA.instructorInitials)
    const resolvedDetailHref = detailHref ?? DEFAULT_TODAY_DATA.detailHref
    const resolvedJoinHref = joinHref ?? DEFAULT_TODAY_DATA.joinHref

    return (
      <div className="schedule-container">
        <article className="live-card">
          <div className="live-top">
            <div className="live-badge">
              <span className="live-dot" />
              {liveBadge ?? DEFAULT_TODAY_DATA.liveBadge}
            </div>

            <div className="zoom-info">
              <svg
                width="28"
                height="28"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
              >
                <rect x="3" y="4" width="18" height="16" rx="2" />
                <circle cx="9" cy="10" r="2" />
                <path d="M6 16c1-2 5-2 6 0M14 9h4" />
              </svg>
              {meetingInfo ?? DEFAULT_TODAY_DATA.meetingInfo}
            </div>
          </div>

          <div className="course-category">
            {category ?? DEFAULT_TODAY_DATA.category}
          </div>

          <h2 className="course-title">{title ?? DEFAULT_TODAY_DATA.title}</h2>

          <div className="instructor">
            <div className="instructor-avatar">{resolvedInitials}</div>
            <div>
              <div className="instructor-name">{resolvedInstructorName}</div>
              <div className="instructor-role">
                {instructorRole ?? DEFAULT_TODAY_DATA.instructorRole}
              </div>
            </div>
          </div>

          <div className="schedule-info">
            <div className="info-item">
              <svg
                className="info-icon"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
              >
                <rect x="3" y="5" width="18" height="16" rx="1" />
                <path d="M16 3v4M8 3v4M3 10h18" />
              </svg>

              <div>
                <div className="info-label">Hari &amp; Tanggal</div>
                <div className="info-value">
                  {dateLabel ?? DEFAULT_TODAY_DATA.dateLabel}
                </div>
              </div>
            </div>

            <div className="info-item">
              <svg
                className="info-icon"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
              >
                <circle cx="12" cy="12" r="10" />
                <path d="M12 6v6l4 4" />
              </svg>

              <div>
                <div className="info-label">Waktu Sesi</div>
                <div className="info-value">
                  {timeLabel ?? DEFAULT_TODAY_DATA.timeLabel}
                </div>
              </div>
            </div>
          </div>

          <div className="card-actions">
            <a
              href={resolvedDetailHref}
              className="card-upcoming-btn card-upcoming-btn-secondary"
              onClick={(event) => {
                if (resolvedDetailHref === '#') event.preventDefault()
                if (onDetailClick) onDetailClick(event)
              }}
            >
              {detailLabel ?? DEFAULT_TODAY_DATA.detailLabel}
            </a>

            <a
              href={resolvedJoinHref}
              className="card-upcoming-btn card-upcoming-btn-primary"
              onClick={(event) => {
                if (resolvedJoinHref === '#') event.preventDefault()
                if (onJoinClick) onJoinClick(event)
              }}
            >
              <svg
                width="28"
                height="28"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="2"
              >
                <rect x="3" y="5" width="13" height="14" rx="1" />
                <path d="m16 10 5-3v10l-5-3" />
              </svg>
              {joinLabel ?? DEFAULT_TODAY_DATA.joinLabel}
            </a>
          </div>
        </article>
      </div>
    )
  }

  const resolvedReminderHref = reminderHref ?? DEFAULT_UPCOMING_DATA.reminderHref

  return (
    <div className="schedule-container">
      <article className="upcoming-card">
        <div className="upcoming-header">
          <div className="upcoming-category">
            {category ?? DEFAULT_UPCOMING_DATA.category}
          </div>

          <span className="status-badge">
            {status ?? DEFAULT_UPCOMING_DATA.status}
          </span>
        </div>

        <h2 className="upcoming-title">
          {title ?? DEFAULT_UPCOMING_DATA.title}
        </h2>

        <div className="upcoming-instructor">
          Instruktur: {instructorName ?? DEFAULT_UPCOMING_DATA.instructorName}
        </div>

        <hr className="upcoming-divider" />

        <div className="upcoming-footer">
          <div className="upcoming-date">
            <svg
              width="26"
              height="26"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <rect x="3" y="5" width="18" height="16" rx="2" />
              <path d="M16 3v4M8 3v4M3 10h18" />
              <circle cx="12" cy="15" r="1" />
            </svg>

            {scheduleLabel ?? DEFAULT_UPCOMING_DATA.scheduleLabel}
          </div>

          <a
            href={resolvedReminderHref}
            className="reminder-link"
            onClick={(event) => {
              if (resolvedReminderHref === '#') event.preventDefault()
              if (onReminderClick) onReminderClick(event)
            }}
          >
            {reminderLabel ?? DEFAULT_UPCOMING_DATA.reminderLabel}
          </a>
        </div>
      </article>
    </div>
  )
}

export default CardUpcomingClass
