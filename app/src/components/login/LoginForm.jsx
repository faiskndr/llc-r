import { useId, useState } from 'react'
import {
  ArrowRightIcon,
  EyeIcon,
  EyeOffIcon,
  GoogleIcon,
  LockIcon,
  MailIcon,
  SupportAgentIcon,
} from './LoginIcons'

function validateCredentials({ identifier, password }) {
  const errors = {}
  const trimmedIdentifier = identifier.trim()

  if (!trimmedIdentifier) {
    errors.identifier = 'Email atau ID peserta wajib diisi.'
  } else if (
    trimmedIdentifier.includes('@') &&
    !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(trimmedIdentifier)
  ) {
    errors.identifier = 'Format email tidak valid.'
  }

  if (!password) {
    errors.password = 'Kata sandi wajib diisi.'
  } else if (password.length < 6) {
    errors.password = 'Kata sandi minimal 6 karakter.'
  }

  return errors
}

function LoginForm({
  status = 'empty',
  isSubmitting = false,
  authError = '',
  emptyMessage = '',
  onSubmit,
  onGoogleLogin,
  onForgotPassword,
  onRegister,
  onHelpCenter,
}) {
  const [identifier, setIdentifier] = useState('')
  const [password, setPassword] = useState('')
  const [remember, setRemember] = useState(false)
  const [showPassword, setShowPassword] = useState(false)
  const [fieldErrors, setFieldErrors] = useState({})

  const identifierId = useId()
  const identifierErrorId = useId()
  const passwordId = useId()
  const passwordErrorId = useId()

  const handleIdentifierChange = (event) => {
    const value = event.target.value
    setIdentifier(value)
    if (fieldErrors.identifier) {
      setFieldErrors((prev) => ({ ...prev, identifier: '' }))
    }
  }

  const handlePasswordChange = (event) => {
    const value = event.target.value
    setPassword(value)
    if (fieldErrors.password) {
      setFieldErrors((prev) => ({ ...prev, password: '' }))
    }
  }

  const handleFormSubmit = async (event) => {
    event.preventDefault()
    if (isSubmitting) return

    const errors = validateCredentials({ identifier, password })
    if (Object.keys(errors).length > 0) {
      setFieldErrors(errors)
      return
    }

    setFieldErrors({})
    await onSubmit?.({
      identifier: identifier.trim(),
      password,
      remember,
    })
  }

  return (
    <section className="login-form-panel" aria-labelledby="login-form-heading">
      <div className="login-form-container">
        <div className="login-form-header">
          <h2 id="login-form-heading" className="login-form-title">
            Masuk ke Akun Anda
          </h2>
          <p className="login-form-subtitle">
            Gunakan email atau ID peserta yang terdaftar.
          </p>
        </div>

        {status === 'loading' && (
          <div className="login-status-banner" role="status" aria-live="polite">
            <span className="login-spinner" aria-hidden="true" />
            <span>Memverifikasi kredensial dengan server...</span>
          </div>
        )}

        {status === 'empty' && emptyMessage && (
          <div className="login-empty-banner" role="status" aria-live="polite">
            {emptyMessage}
          </div>
        )}

        {status === 'error' && authError && (
          <div className="login-alert" role="alert">
            {authError}
          </div>
        )}

        <form className="login-form" onSubmit={handleFormSubmit} noValidate>
          <div className="login-field">
            <label className="login-label" htmlFor={identifierId}>
              Email atau ID Peserta
            </label>
            <div className="login-input-wrapper">
              <span className="login-input-icon">
                <MailIcon size={20} />
              </span>
              <input
                id={identifierId}
                name="identifier"
                type="text"
                autoComplete="username"
                className={`login-input${fieldErrors.identifier ? ' is-invalid' : ''}`}
                placeholder="contoh: siti.rahma@email.com"
                value={identifier}
                onChange={handleIdentifierChange}
                disabled={isSubmitting}
                aria-invalid={Boolean(fieldErrors.identifier)}
                aria-describedby={
                  fieldErrors.identifier ? identifierErrorId : undefined
                }
                required
              />
            </div>
            {fieldErrors.identifier && (
              <p id={identifierErrorId} className="login-field-error" role="alert">
                {fieldErrors.identifier}
              </p>
            )}
          </div>

          <div className="login-field">
            <label className="login-label" htmlFor={passwordId}>
              Kata Sandi
            </label>
            <div className="login-input-wrapper">
              <span className="login-input-icon">
                <LockIcon size={20} />
              </span>
              <input
                id={passwordId}
                name="password"
                type={showPassword ? 'text' : 'password'}
                autoComplete="current-password"
                className={`login-input login-input-password${fieldErrors.password ? ' is-invalid' : ''}`}
                placeholder="Masukkan kata sandi Anda"
                value={password}
                onChange={handlePasswordChange}
                disabled={isSubmitting}
                aria-invalid={Boolean(fieldErrors.password)}
                aria-describedby={
                  fieldErrors.password ? passwordErrorId : undefined
                }
                required
              />
              <button
                type="button"
                className="login-password-toggle"
                onClick={() => setShowPassword((prev) => !prev)}
                aria-label={
                  showPassword ? 'Sembunyikan kata sandi' : 'Tampilkan kata sandi'
                }
                aria-pressed={showPassword}
                disabled={isSubmitting}
              >
                {showPassword ? <EyeOffIcon size={20} /> : <EyeIcon size={20} />}
              </button>
            </div>
            {fieldErrors.password && (
              <p id={passwordErrorId} className="login-field-error" role="alert">
                {fieldErrors.password}
              </p>
            )}
          </div>

          <div className="login-options">
            <label className="login-checkbox-label">
              <input
                type="checkbox"
                name="remember"
                className="login-checkbox"
                checked={remember}
                onChange={(event) => setRemember(event.target.checked)}
                disabled={isSubmitting}
              />
              <span>Ingat saya</span>
            </label>

            <a
              className="login-link"
              href="#lupa-sandi"
              onClick={(event) => {
                event.preventDefault()
                onForgotPassword?.()
              }}
            >
              Lupa kata sandi?
            </a>
          </div>

          <button
            type="submit"
            className="login-submit-btn"
            disabled={isSubmitting}
          >
            <span>{isSubmitting ? 'Memproses...' : 'Masuk ke Portal'}</span>
            {!isSubmitting && <ArrowRightIcon size={18} />}
          </button>
        </form>

        <div className="login-divider" role="separator">
          <span>atau</span>
        </div>

        <button
          type="button"
          className="login-google-btn"
          onClick={() => onGoogleLogin?.()}
          disabled={isSubmitting}
        >
          <GoogleIcon size={16} />
          <span>Masuk dengan Akun Google</span>
        </button>

        <div className="login-bottom-links">
          <p className="login-register-text">
            Belum memiliki akun?{' '}
            <a
              className="login-link"
              href="#daftar"
              onClick={(event) => {
                event.preventDefault()
                onRegister?.()
              }}
            >
              Daftar Sekarang
            </a>
          </p>

          <a
            className="login-support-link"
            href="#pusat-bantuan"
            onClick={(event) => {
              event.preventDefault()
              onHelpCenter?.()
            }}
          >
            <SupportAgentIcon size={16} />
            <span>Pusat Bantuan</span>
          </a>
        </div>
      </div>
    </section>
  )
}

export default LoginForm
