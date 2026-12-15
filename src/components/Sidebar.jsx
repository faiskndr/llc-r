import { useState, useEffect } from 'react'
import './Sidebar.css'

const DEFAULT_MENU_ITEMS = [
  {
    id: 'dashboard',
    label: 'Dashboard',
    href: '#',
    icon: (
      <svg viewBox="0 0 24 24">
        <path d="M3 10L12 3L21 10V21H14V14H10V21H3V10Z" />
      </svg>
    ),
  },
  {
    id: 'kelas-saya',
    label: 'Kelas Saya',
    href: '#',
    icon: (
      <svg viewBox="0 0 24 24">
        <path d="M2 8L12 3L22 8L12 13L2 8Z" />
        <path d="M6 10V16L12 20L18 16V10" />
        <path d="M22 8V15" />
      </svg>
    ),
  },
  {
    id: 'materi-tersimpan',
    label: 'Materi Tersimpan',
    href: '#',
    icon: (
      <svg viewBox="0 0 24 24">
        <path d="M5 3H19V21L12 17L5 21V3Z" />
      </svg>
    ),
  },
  {
    id: 'profil',
    label: 'Profil',
    href: '#',
    icon: (
      <svg viewBox="0 0 24 24">
        <circle cx="12" cy="7" r="4" />
        <path d="M3 21V19C3 15 7 13 12 13C17 13 21 15 21 19V21H3Z" />
      </svg>
    ),
  },
]

function Sidebar({
  activePage: activePageProp,
  defaultActivePage = 'dashboard',
  menuItems = DEFAULT_MENU_ITEMS,
  brandTitle = 'EduKasi Terbuka',
  brandSubtitle = 'Akses Belajar Mandiri',
  semesterTitle = 'Semester Ganjil',
  semesterLevel = 'Tingkat Lanjutan • Periode',
  semesterPeriod = '2024/2025',
  helpLabel = 'Pusat Bantuan',
  helpHref = '#',
  onNavigate,
  onHelpClick,
}) {
  const [internalActivePage, setInternalActivePage] =
    useState(defaultActivePage)
  const [isMobileMenuOpen, setIsMobileMenuOpen] = useState(false)

  const currentActivePage = activePageProp ?? internalActivePage

  useEffect(() => {
    document.body.classList.toggle('menu-open', isMobileMenuOpen)
    return () => {
      document.body.classList.remove('menu-open')
    }
  }, [isMobileMenuOpen])

  const handleMenuClick = (event, item) => {
    if (item.href === '#') {
      event.preventDefault()
    }

    if (activePageProp === undefined) {
      setInternalActivePage(item.id)
    }

    setIsMobileMenuOpen(false)

    if (onNavigate) {
      onNavigate({ page: item.id, label: item.label })
    }

    window.dispatchEvent(
      new CustomEvent('sidebar-navigated', {
        detail: { page: item.id, label: item.label },
      })
    )
  }

  return (
    <>
      <header className="mobile-header">
        <button
          type="button"
          className="menu-toggle"
          aria-label={isMobileMenuOpen ? 'Tutup menu' : 'Buka menu'}
          aria-expanded={isMobileMenuOpen}
          aria-controls="sidebar"
          onClick={() => setIsMobileMenuOpen((prev) => !prev)}
        >
          <svg viewBox="0 0 24 24">
            <path d="M3 6H21M3 12H21M3 18H21" />
          </svg>
        </button>

        <h2>{brandTitle}</h2>
      </header>

      {/* OVERLAY */}
      <div
        className={`sidebar-overlay${isMobileMenuOpen ? ' show' : ''}`}
        onClick={() => setIsMobileMenuOpen(false)}
        aria-hidden="true"
      />

      {/* SIDEBAR */}
      <aside
        className={`sidebar${isMobileMenuOpen ? ' open' : ''}`}
        id="sidebar"
      >
        {/* BRAND */}
        <div className="brand">
          <div className="brand-logo">
            <svg
              viewBox="0 0 48 48"
              fill="none"
              stroke="currentColor"
              strokeWidth="3"
              strokeLinecap="round"
              strokeLinejoin="round"
            >
              <circle cx="24" cy="9" r="6" />
              <path d="M24 23C17 16 9 17 7 18V39C14 36 20 37 24 43" />
              <path d="M24 23C31 16 39 17 41 18V39C34 36 28 37 24 43" />
              <path d="M24 23V43" />
            </svg>
          </div>

          <div className="brand-info">
            <h1>{brandTitle}</h1>
            <p>{brandSubtitle}</p>
          </div>
        </div>

        {/* NAVIGATION */}
        <nav className="nav-menu">
          {menuItems.map((item) => {
            const isActive = currentActivePage === item.id
            return (
              <a
                key={item.id}
                href={item.href}
                className={`nav-item${isActive ? ' active' : ''}`}
                data-page={item.id}
                aria-current={isActive ? 'page' : undefined}
                onClick={(event) => handleMenuClick(event, item)}
              >
                {item.icon}
                <span>{item.label}</span>
              </a>
            )
          })}
        </nav>

        {/* BOTTOM */}
        <div className="sidebar-bottom">
          <div className="semester-card">
            <div className="semester-title">
              <svg viewBox="0 0 24 24">
                <path d="M2 8L12 3L22 8L12 13L2 8Z" />
                <path d="M6 10V16L12 20L18 16V10" />
                <path d="M22 8V15" />
              </svg>
              <span>{semesterTitle}</span>
            </div>

            <p className="semester-description">
              {semesterLevel}
              <br />
              {semesterPeriod}
            </p>
          </div>

          <a
            href={helpHref}
            className="help-link"
            onClick={(event) => {
              if (helpHref === '#') {
                event.preventDefault()
              }
              if (onHelpClick) {
                onHelpClick(event)
              }
            }}
          >
            <svg viewBox="0 0 24 24">
              <circle cx="12" cy="12" r="10" />
              <path d="M9.5 9A2.5 2.5 0 0 1 14 7.5C14 10 12 10 12 13" />
              <path d="M12 17H12.01" />
            </svg>
            <span>{helpLabel}</span>
          </a>
        </div>
      </aside>
    </>
  )
}

export default Sidebar
