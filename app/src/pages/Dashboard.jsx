import CardSummary from '../components/CardSummary'
import CardClass from '../components/CardClass'
import CardUpcomingClass from '../components/CardUpcomingClass'
import CardActivity from '../components/CardActivity'
import {
  useDashboardSummary,
  useMyClasses,
  useUpcomingClasses,
} from '../hooks/useDashboard'
import './Dashboard.css'

const MY_CLASS_PAGE_SIZE = 2
const UPCOMING_CLASS_PAGE_SIZE = 2

function buildSummaryItems(summary, isLoading) {
  if (isLoading || !summary) {
    const placeholder = isLoading ? 'Memuat...' : '-'
    return [
      { id: 'kelas-aktif', label: 'KELAS AKTIF', value: placeholder },
      { id: 'sesi-tatap-muka', label: 'SESI TATAP MUKA', value: placeholder },
      { id: 'rata-rata-progress', label: 'RATA-RATA PROGRESS', value: placeholder },
      { id: 'runtutan-belajar', label: 'RUNTUTAN BELAJAR', value: placeholder },
    ]
  }

  return [
    {
      id: 'kelas-aktif',
      label: 'KELAS AKTIF',
      value: `${summary.userClassCount} Kelas Terdaftar`,
    },
    {
      id: 'sesi-tatap-muka',
      label: 'SESI TATAP MUKA',
      value: `${summary.currentSessionCount} Sesi Terjadwal`,
    },
    {
      id: 'rata-rata-progress',
      label: 'RATA-RATA PROGRESS',
      value: `${Math.round(summary.averageProgress)}% Selesai`,
    },
    {
      id: 'runtutan-belajar',
      label: 'RUNTUTAN BELAJAR',
      value: `${summary.learningStreak} Hari Berturut`,
    },
  ]
}

function PaginationControls({ pagination, isLoading, onPrev, onNext, ariaLabel }) {
  if (pagination.totalPages <= 1) {
    return null
  }

  return (
    <div className="pagination-controls" aria-label={ariaLabel}>
      <button
        type="button"
        className="pagination-btn"
        disabled={!pagination.hasPrev || isLoading}
        onClick={onPrev}
      >
        Sebelumnya
      </button>
      <span className="pagination-info">
        Halaman {pagination.page} dari {pagination.totalPages}
      </span>
      <button
        type="button"
        className="pagination-btn"
        disabled={!pagination.hasNext || isLoading}
        onClick={onNext}
      >
        Berikutnya
      </button>
    </div>
  )
}

function Dashboard({
  token,
  summaryItems,
  activityChildren,
}) {
  const summaryState = useDashboardSummary(token, { enabled: !summaryItems })
  const myClassesState = useMyClasses(token, { pageSize: MY_CLASS_PAGE_SIZE })
  const upcomingState = useUpcomingClasses(token, {
    pageSize: UPCOMING_CLASS_PAGE_SIZE,
  })

  const resolvedSummaryItems =
    summaryItems ?? buildSummaryItems(summaryState.summary, summaryState.isLoading)

  return (
    <div className="page-dashboard">
      <h1>Selamat Datang</h1>

      {summaryState.error && (
        <div className="summary-error" role="alert">
          <span>{summaryState.error}</span>
          <button
            type="button"
            className="summary-retry-btn"
            onClick={summaryState.retry}
          >
            Coba Lagi
          </button>
        </div>
      )}

      <div className="summary">
        {resolvedSummaryItems.map((item) => (
          <CardSummary
            key={item.id ?? item.label}
            label={item.label}
            value={item.value}
            icon={item.icon}
          />
        ))}
      </div>

      <div className="section-header">
        <h1>Kelas Saya</h1>
        <PaginationControls
          pagination={myClassesState.pagination}
          isLoading={myClassesState.isLoading}
          onPrev={myClassesState.prevPage}
          onNext={myClassesState.nextPage}
          ariaLabel="Navigasi halaman kelas saya"
        />
      </div>

      {myClassesState.error && (
        <div className="summary-error" role="alert">
          <span>{myClassesState.error}</span>
          <button
            type="button"
            className="summary-retry-btn"
            onClick={myClassesState.retry}
          >
            Coba Lagi
          </button>
        </div>
      )}

      <div className="my-class">
        {myClassesState.isLoading ? (
          <p className="dashboard-state-text">Memuat daftar kelas...</p>
        ) : myClassesState.items.length === 0 && !myClassesState.error ? (
          <p className="dashboard-state-text">Belum ada kelas yang terdaftar.</p>
        ) : (
          myClassesState.items.map((course) => (
            <CardClass
              key={course.classId}
              status={course.status}
              meetingStatus={course.meetingStatus}
              title={course.title}
              instructor={course.instructor}
              materialsCount={course.materialsCount}
              completedMaterials={course.completedMaterials}
              quizzesCount={course.quizzesCount}
              sessionBadge={course.sessionBadge}
              actionHref={`/courses/${course.classId}`}
            />
          ))
        )}
      </div>

      <div className="activity-container">
        <div className="upcoming-class">
          <div className="section-header">
            <h1>Jadwal Kelas Terdekat</h1>
            <PaginationControls
              pagination={upcomingState.pagination}
              isLoading={upcomingState.isLoading}
              onPrev={upcomingState.prevPage}
              onNext={upcomingState.nextPage}
              ariaLabel="Navigasi halaman jadwal kelas terdekat"
            />
          </div>

          {upcomingState.error && (
            <div className="summary-error" role="alert">
              <span>{upcomingState.error}</span>
              <button
                type="button"
                className="summary-retry-btn"
                onClick={upcomingState.retry}
              >
                Coba Lagi
              </button>
            </div>
          )}

          {upcomingState.isLoading ? (
            <p className="dashboard-state-text">Memuat jadwal kelas terdekat...</p>
          ) : upcomingState.items.length === 0 && !upcomingState.error ? (
            <p className="dashboard-state-text">
              Belum ada jadwal kelas terdekat.
            </p>
          ) : (
            upcomingState.items.map((session) => (
              <CardUpcomingClass
                key={session.id}
                isStartToday={session.isStartToday}
                category={session.category}
                title={session.title}
                instructorName={session.instructorName}
                instructorRole={session.instructorRole}
                instructorInitials={session.instructorInitials}
                liveBadge={session.liveBadge}
                meetingInfo={session.meetingInfo}
                dateLabel={session.dateLabel}
                timeLabel={session.timeLabel}
                detailHref={session.detailHref}
                joinHref={session.joinHref}
                status={session.status}
                scheduleLabel={session.scheduleLabel}
              />
            ))
          )}
        </div>

        <div className="activity">
          <h1>Aktivitas</h1>
          <div className="activity-panel">
            <div className="activity-panel-header">
              <h3>Aktivitas Kelas Hari Ini</h3>
              <span>Agenda Terhubung</span>
            </div>

            <div className="activity-list">
              {activityChildren ?? <CardActivity />}
            </div>

            <div className="learning-info">
              <strong>&#9432; &nbsp; Alur Pembelajaran</strong>
              <p>
                Masuk ke kelas pilihan Anda untuk mengakses silabus materi,
                ruang diskusi, dan kuis evaluasi terpadu.
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}

export default Dashboard
