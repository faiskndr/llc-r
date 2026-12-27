import CardSummary from '../components/CardSummary'
import CardClass from '../components/CardClass'
import CardUpcomingClass from '../components/CardUpcomingClass'
import CardActivity from '../components/CardActivity'
import './Dashboard.css'

const SUMMARY_ITEMS = [
  { id: 'kelas-aktif', label: 'KELAS AKTIF' },
  { id: 'sesi-tatap-muka', label: 'SESI TATAP MUKA' },
  { id: 'rata-rata-progress', label: 'RATA-RATA PROGRESS' },
  { id: 'runtutan-belajar', label: 'RUNTUTAN BELAJAR' },
]

function Dashboard({
  summaryItems = SUMMARY_ITEMS,
  activityChildren,
}) {
  return (
    <div className="page-dashboard">
      <h1>Selamat Datang</h1>

      <div className="summary">
        {summaryItems.map((item) => (
          <CardSummary
            key={item.id ?? item.label}
            label={item.label}
            value={item.value}
            icon={item.icon}
          />
        ))}
      </div>

      <h1>Kelas Saya</h1>
      <div className="my-class">
        <CardClass />
        <CardClass />
      </div>

      <div className="activity-container">
        <div className="upcoming-class">
          <h1>Jadwal Kelas Terdekat</h1>
          <CardUpcomingClass isStartToday />
          <CardUpcomingClass isStartToday={false} />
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
