import Sidebar from './components/Sidebar'
import TopNavbar from './components/TopNavbar'
import Dashboard from './pages/Dashboard'
import Login from './pages/Login'
import { AUTH_STATUS, useAuth } from './hooks/useAuth'
import './App.css'

function App() {
  const {
    user,
    token,
    status,
    isLoading,
    isVerifyingSession,
    isAuthenticated,
    authError,
    emptyMessage,
    login,
    loginWithGoogle,
    logout,
    retrySessionCheck,
    resetToLogin,
  } = useAuth()

  if (isVerifyingSession) {
    return (
      <div className="login-page">
        <main className="login-session-state">
          <div className="login-session-card" role="status" aria-live="polite">
            <span className="login-spinner" aria-hidden="true" />
            <h2>Memuat Sesi Akun</h2>
            <p>Sedang memverifikasi sesi login Anda dengan server...</p>
          </div>
        </main>
      </div>
    )
  }

  if (!isAuthenticated && status === AUTH_STATUS.ERROR && user) {
    return (
      <div className="login-page">
        <main className="login-session-state">
          <div className="login-session-card" role="alert">
            <h2>Gagal Memverifikasi Sesi</h2>
            <p>{authError}</p>
            <div className="login-session-actions">
              <button
                type="button"
                className="login-submit-btn"
                onClick={retrySessionCheck}
              >
                Coba Lagi
              </button>
              <button
                type="button"
                className="login-google-btn"
                onClick={resetToLogin}
              >
                Masuk Ulang
              </button>
            </div>
          </div>
        </main>
      </div>
    )
  }

  if (!isAuthenticated) {
    return (
      <Login
        status={status}
        isSubmitting={isLoading}
        authError={authError}
        emptyMessage={emptyMessage}
        onLogin={login}
        onGoogleLogin={loginWithGoogle}
      />
    )
  }

  return (
    <>
      <Sidebar
        semesterTitle={user.semesterLabel}
        semesterLevel={`${user.levelLabel} • Periode`}
        semesterPeriod={user.academicPeriod}
      />
      <div className="main-wrapper">
        <TopNavbar
          userName={user.name}
          userStatus={user.status}
          userAvatar={user.avatarUrl}
          onLogout={logout}
        />
        <main className="content-area">
          <Dashboard token={token} />
        </main>
      </div>
    </>
  )
}

export default App
