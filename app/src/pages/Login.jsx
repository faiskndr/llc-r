import { useState, useCallback } from 'react'
import LoginHeader from '../components/login/LoginHeader'
import LoginBrandingPanel from '../components/login/LoginBrandingPanel'
import LoginForm from '../components/login/LoginForm'
import LoginFooter from '../components/login/LoginFooter'
import './Login.css'

function Login({
  status = 'empty',
  isSubmitting = false,
  authError = '',
  emptyMessage = '',
  onLogin,
  onGoogleLogin,
  onForgotPassword,
  onRegister,
  onHelpClick,
}) {
  const [infoNotice, setInfoNotice] = useState('')

  const showNotice = useCallback((message) => {
    setInfoNotice(message)
  }, [])

  const handleForgotPassword = useCallback(() => {
    if (onForgotPassword) {
      onForgotPassword()
      return
    }
    showNotice(
      'Hubungi administrator kelas atau Pusat Bantuan untuk mereset kata sandi Anda.'
    )
  }, [onForgotPassword, showNotice])

  const handleRegister = useCallback(() => {
    if (onRegister) {
      onRegister()
      return
    }
    showNotice(
      'Pendaftaran akun baru dilakukan melalui tautan undangan kelas atau Pusat Bantuan.'
    )
  }, [onRegister, showNotice])

  const handleHelp = useCallback(() => {
    if (onHelpClick) {
      onHelpClick()
      return
    }
    showNotice(
      'Pusat Bantuan Edukasi Terbuka siap membantu di bantuan@edukasiterbuka.id.'
    )
  }, [onHelpClick, showNotice])

  const handleFooterLink = useCallback(
    (link) => {
      if (link.id === 'bantuan') {
        handleHelp()
        return
      }
      showNotice(`Halaman ${link.label} akan segera tersedia.`)
    },
    [handleHelp, showNotice]
  )

  return (
    <div className="login-page">
      <LoginHeader onHelpClick={handleHelp} />

      <main className="login-main">
        {infoNotice && (
          <div className="login-notice" role="status" aria-live="polite">
            <span>{infoNotice}</span>
            <button
              type="button"
              className="login-notice-close"
              onClick={() => setInfoNotice('')}
              aria-label="Tutup pemberitahuan"
            >
              ×
            </button>
          </div>
        )}

        <div className="login-card">
          <LoginBrandingPanel />
          <LoginForm
            status={status}
            isSubmitting={isSubmitting}
            authError={authError}
            emptyMessage={emptyMessage}
            onSubmit={onLogin}
            onGoogleLogin={onGoogleLogin}
            onForgotPassword={handleForgotPassword}
            onRegister={handleRegister}
            onHelpCenter={handleHelp}
          />
        </div>
      </main>

      <LoginFooter onLinkClick={handleFooterLink} />
    </div>
  )
}

export default Login
