import { useState, useEffect } from 'react'
import './TopNavbar.css'

function TopNavbar({
  activePage: activePageProp,
  portalLabel = 'Portal Siswa',
  portalHref = '#',
  userName = 'Siti Rahma',
  userStatus = 'Pelajar Aktif',
  userAvatar = 'https://i.pravatar.cc/100?img=47',
  hasNotification = true,
  onNotificationClick,
  onProfileClick,
  onLogout,
}) {
  const [navigatedPage, setNavigatedPage] = useState(null)

  useEffect(() => {
    const handleSidebarNavigate = (event) => {
      const nextLabel = event.detail?.label ?? event.detail?.page
      if (nextLabel) {
        setNavigatedPage(nextLabel)
      }
    }

    window.addEventListener('sidebar-navigated', handleSidebarNavigate)
    return () => {
      window.removeEventListener('sidebar-navigated', handleSidebarNavigate)
    }
  }, [])

  const currentPage = activePageProp ?? navigatedPage ?? 'Dashboard'

  return (
    <header className="top-navbar">
      {/* Breadcrumb */}
      <nav className="breadcrumb" aria-label="Breadcrumb">
        <a href={portalHref}>{portalLabel}</a>
        <span className="breadcrumb-separator">/</span>
        <span className="breadcrumb-current">{currentPage}</span>
      </nav>

      {/* Header Actions */}
      <div className="navbar-actions">
        {/* Notification */}
        <button
          type="button"
          className="notification-btn"
          aria-label="Notifikasi"
          onClick={onNotificationClick}
        >
          <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          >
            <path d="M18 8a6 6 0 0 0-12 0c0 7-3 7-3 9h18c0-2-3-2-3-9" />
            <path d="M10 21h4" />
          </svg>
          {hasNotification && <span className="notification-dot" />}
        </button>

        {/* Divider */}
        <div className="navbar-divider" />

        {/* User Profile */}
        <button
          type="button"
          className="user-profile"
          onClick={onProfileClick}
        >
          <img
            className="user-avatar"
            src={userAvatar}
            alt={`Foto profil ${userName}`}
          />

          <span className="user-info">
            <span className="user-name">{userName}</span>
            <span className="user-status">{userStatus}</span>
          </span>
        </button>

        {onLogout && (
          <button
            type="button"
            className="logout-btn"
            onClick={onLogout}
            aria-label="Keluar dari akun"
          >
            Keluar
          </button>
        )}
      </div>
    </header>
  )
}

export default TopNavbar
