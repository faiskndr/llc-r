import { useState } from 'react'
import { BookOpenIcon, CheckCircleIcon } from './LoginIcons'

const DEFAULT_ILLUSTRATION_URL =
  'https://lh3.googleusercontent.com/aida-public/AB6AXuDs5uezb5tsZwWra__KoxTFA2VVSYzuJnlRFV6E2F8S4pThzfyPMWZwpK1LkqFogb8vp4MG5hsCexfFa4NQSESr8mcdgcJpbsDdyp9FE7k-CkzheOAVL8K2bBcT_1YgTE2pOmJDKKGdTe_0rcCUdfvLDHYAT8QDUkPwmDjy7QJwCdk9Agr0K8n6KqlpM5tRjXmanTiK47Q3vZm_MsxtpdFugY22NQ9rU-vpT0vb'

function FallbackIllustration() {
  return (
    <div
      className="login-illustration-fallback"
      role="img"
      aria-label="Ilustrasi pembelajaran digital Edukasi Terbuka"
    >
      <svg viewBox="0 0 360 200" fill="none" xmlns="http://www.w3.org/2000/svg">
        <rect width="360" height="200" rx="8" fill="#E8F5EE" />
        <circle cx="64" cy="48" r="34" fill="#CAEAD6" opacity="0.7" />
        <circle cx="308" cy="162" r="46" fill="#95F8A7" opacity="0.35" />
        <rect
          x="52"
          y="58"
          width="116"
          height="84"
          rx="10"
          fill="#FFFFFF"
          stroke="#BECABC"
          strokeWidth="1.5"
        />
        <path d="M110 58V142" stroke="#BECABC" strokeWidth="1.5" />
        <rect x="66" y="76" width="32" height="6" rx="3" fill="#15803D" />
        <rect x="66" y="90" width="28" height="4" rx="2" fill="#AFCEBA" />
        <rect x="66" y="100" width="32" height="4" rx="2" fill="#CAEAD6" />
        <rect x="122" y="76" width="32" height="6" rx="3" fill="#00652C" />
        <rect x="122" y="90" width="26" height="4" rx="2" fill="#AFCEBA" />
        <rect x="122" y="100" width="30" height="4" rx="2" fill="#CAEAD6" />
        <rect
          x="192"
          y="48"
          width="116"
          height="104"
          rx="12"
          fill="#FFFFFF"
          stroke="#15803D"
          strokeWidth="2"
        />
        <rect x="206" y="64" width="88" height="44" rx="6" fill="#F2F4F6" />
        <rect x="216" y="76" width="52" height="6" rx="3" fill="#15803D" />
        <rect x="216" y="88" width="68" height="4" rx="2" fill="#6F7A6E" opacity="0.5" />
        <rect x="206" y="120" width="58" height="16" rx="8" fill="#15803D" />
      </svg>
    </div>
  )
}

function LoginBrandingPanel({
  badgeText = 'Portal Siswa & Akses Belajar Mandiri',
  title = 'Selamat Datang Kembali',
  subtitle = 'Masuk untuk melanjutkan pembelajaran berbasis kelas dan memantau progres Anda.',
  caption = 'Progres belajar tersimpan otomatis di setiap modul',
  illustrationUrl = DEFAULT_ILLUSTRATION_URL,
}) {
  const [imageError, setImageError] = useState(false)

  return (
    <section className="login-branding-panel" aria-label="Informasi portal">
      <div className="login-accent login-accent-top" aria-hidden="true" />
      <div className="login-accent login-accent-bottom" aria-hidden="true" />

      <div className="login-branding-copy">
        <div className="login-badge">
          <BookOpenIcon size={16} />
          <span>{badgeText}</span>
        </div>

        <h1 className="login-branding-title">{title}</h1>
        <p className="login-branding-subtitle">{subtitle}</p>
      </div>

      <div className="login-branding-visual">
        <div className="login-illustration-frame">
          {!imageError && illustrationUrl ? (
            <img
              className="login-illustration-img"
              src={illustrationUrl}
              alt="Ilustrasi pembelajaran digital Edukasi Terbuka"
              loading="lazy"
              onError={() => setImageError(true)}
            />
          ) : (
            <FallbackIllustration />
          )}
        </div>

        <div className="login-branding-note">
          <CheckCircleIcon className="login-note-icon" size={20} />
          <span>{caption}</span>
        </div>
      </div>
    </section>
  )
}

export default LoginBrandingPanel
