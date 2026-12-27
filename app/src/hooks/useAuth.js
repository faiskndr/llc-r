import { useState, useEffect, useCallback, useRef } from 'react'
import {
  AuthApiError,
  fetchCurrentUser,
  loginWithCredentials,
  logoutSession,
} from '../services/authApi'

const AUTH_STORAGE_KEY = 'edukasi_terbuka_auth_session'

/**
 * Empat keadaan data API autentikasi:
 * - 'loading' : sedang memuat (verifikasi sesi / proses login)
 * - 'success' : berhasil memuat data pengguna terautentikasi
 * - 'empty'   : tidak ada sesi aktif atau respons server kosong
 * - 'error'   : terjadi galat jaringan atau autentikasi
 */
export const AUTH_STATUS = {
  LOADING: 'loading',
  SUCCESS: 'success',
  EMPTY: 'empty',
  ERROR: 'error',
}

function readStoredSession() {
  try {
    const localRaw = window.localStorage.getItem(AUTH_STORAGE_KEY)
    if (localRaw) {
      return { ...JSON.parse(localRaw), remember: true }
    }
    const sessionRaw = window.sessionStorage.getItem(AUTH_STORAGE_KEY)
    if (sessionRaw) {
      return { ...JSON.parse(sessionRaw), remember: false }
    }
    return null
  } catch {
    return null
  }
}

function persistSession(session, remember) {
  try {
    window.localStorage.removeItem(AUTH_STORAGE_KEY)
    window.sessionStorage.removeItem(AUTH_STORAGE_KEY)

    if (!session) return

    const storage = remember ? window.localStorage : window.sessionStorage
    storage.setItem(AUTH_STORAGE_KEY, JSON.stringify(session))
  } catch {
    // Abaikan error storage pada mode privat / kuota penuh
  }
}

function normalizeUser(rawUser) {
  if (!rawUser) return null
  return {
    id: rawUser.id,
    studentCode: rawUser.student_code ?? null,
    name: rawUser.full_name || rawUser.name || 'Peserta',
    email: rawUser.email || '',
    role: rawUser.role || 'student',
    avatarUrl: rawUser.avatar_url || 'https://i.pravatar.cc/100?img=47',
    status:
      rawUser.status === 'active'
        ? 'Pelajar Aktif'
        : rawUser.status || 'Pelajar Aktif',
    semesterLabel: rawUser.semester_label || 'Semester Ganjil',
    levelLabel: rawUser.level_label || 'Tingkat Lanjutan',
    academicPeriod: rawUser.academic_period || '2024/2025',
    learningStreakDays: rawUser.learning_streak_days ?? 0,
  }
}

function createInitialAuthState() {
  const stored = readStoredSession()
  const hasToken = Boolean(stored?.token)
  return {
    session: stored,
    user: normalizeUser(stored?.user),
    status: hasToken ? AUTH_STATUS.LOADING : AUTH_STATUS.EMPTY,
    isVerifyingSession: hasToken,
    authError: '',
    emptyMessage: '',
  }
}

export function useAuth() {
  const [authState, setAuthState] = useState(createInitialAuthState)
  const [verifyAttempt, setVerifyAttempt] = useState(0)
  const loginAbortRef = useRef(null)

  const storedToken = authState.session?.token ?? null
  const storedRemember = Boolean(authState.session?.remember)
  const storedExpiresAt = authState.session?.expiresAt ?? null

  useEffect(() => {
    if (!authState.isVerifyingSession || !storedToken) {
      return
    }

    const controller = new AbortController()

    fetchCurrentUser(storedToken, { signal: controller.signal })
      .then((apiUser) => {
        if (!apiUser) {
          persistSession(null, false)
          setAuthState({
            session: null,
            user: null,
            status: AUTH_STATUS.EMPTY,
            isVerifyingSession: false,
            authError: '',
            emptyMessage: 'Data pengguna tidak ditemukan. Silakan masuk kembali.',
          })
          return
        }

        const updatedSession = {
          token: storedToken,
          expiresAt: storedExpiresAt,
          user: apiUser,
          remember: storedRemember,
        }
        persistSession(updatedSession, storedRemember)
        setAuthState({
          session: updatedSession,
          user: normalizeUser(apiUser),
          status: AUTH_STATUS.SUCCESS,
          isVerifyingSession: false,
          authError: '',
          emptyMessage: '',
        })
      })
      .catch((error) => {
        if (error?.name === 'AbortError') return

        if (error instanceof AuthApiError && error.status === 401) {
          persistSession(null, false)
          setAuthState({
            session: null,
            user: null,
            status: AUTH_STATUS.EMPTY,
            isVerifyingSession: false,
            authError: '',
            emptyMessage: 'Sesi Anda telah berakhir. Silakan masuk kembali.',
          })
          return
        }

        setAuthState((prev) => ({
          ...prev,
          status: AUTH_STATUS.ERROR,
          isVerifyingSession: false,
          authError:
            error instanceof Error
              ? error.message
              : 'Gagal memverifikasi sesi akun.',
          emptyMessage: '',
        }))
      })

    return () => {
      controller.abort()
    }
  }, [
    authState.isVerifyingSession,
    storedToken,
    storedExpiresAt,
    storedRemember,
    verifyAttempt,
  ])

  useEffect(() => {
    return () => {
      loginAbortRef.current?.abort()
    }
  }, [])

  const login = useCallback(async ({ identifier, password, remember }) => {
    loginAbortRef.current?.abort()
    const controller = new AbortController()
    loginAbortRef.current = controller

    setAuthState((prev) => ({
      ...prev,
      status: AUTH_STATUS.LOADING,
      authError: '',
      emptyMessage: '',
    }))

    try {
      const result = await loginWithCredentials(
        { identifier, password, remember },
        { signal: controller.signal }
      )

      if (!result || !result.user) {
        setAuthState((prev) => ({
          ...prev,
          status: AUTH_STATUS.EMPTY,
          authError: '',
          emptyMessage: 'Server tidak mengembalikan data akun. Silakan coba lagi.',
        }))
        return null
      }

      const nextSession = {
        token: result.token,
        expiresAt: result.expiresAt,
        user: result.user,
        remember: Boolean(remember),
      }
      persistSession(nextSession, nextSession.remember)

      const normalized = normalizeUser(result.user)
      setAuthState({
        session: nextSession,
        user: normalized,
        status: AUTH_STATUS.SUCCESS,
        isVerifyingSession: false,
        authError: '',
        emptyMessage: '',
      })
      return normalized
    } catch (error) {
      if (error?.name === 'AbortError') {
        return null
      }
      setAuthState((prev) => ({
        ...prev,
        status: AUTH_STATUS.ERROR,
        authError:
          error instanceof Error
            ? error.message
            : 'Gagal masuk ke portal. Silakan coba lagi.',
        emptyMessage: '',
      }))
      return null
    }
  }, [])

  const loginWithGoogle = useCallback(() => {
    setAuthState((prev) => ({
      ...prev,
      status: AUTH_STATUS.ERROR,
      emptyMessage: '',
      authError:
        'Login dengan Google belum tersedia pada backend. Gunakan email atau ID peserta terdaftar.',
    }))
  }, [])

  const logout = useCallback(async () => {
    const activeToken = storedToken
    persistSession(null, false)
    setAuthState({
      session: null,
      user: null,
      status: AUTH_STATUS.EMPTY,
      isVerifyingSession: false,
      authError: '',
      emptyMessage: '',
    })

    if (activeToken) {
      try {
        await logoutSession(activeToken)
      } catch {
        // Sesi lokal sudah dibersihkan meskipun server tidak dapat dijangkau
      }
    }
  }, [storedToken])

  const retrySessionCheck = useCallback(() => {
    setAuthState((prev) => ({
      ...prev,
      status: AUTH_STATUS.LOADING,
      isVerifyingSession: Boolean(prev.session?.token),
      authError: '',
      emptyMessage: '',
    }))
    setVerifyAttempt((prev) => prev + 1)
  }, [])

  const resetToLogin = useCallback(() => {
    persistSession(null, false)
    setAuthState({
      session: null,
      user: null,
      status: AUTH_STATUS.EMPTY,
      isVerifyingSession: false,
      authError: '',
      emptyMessage: '',
    })
  }, [])

  return {
    user: authState.user,
    token: storedToken,
    status: authState.status,
    isLoading: authState.status === AUTH_STATUS.LOADING,
    isVerifyingSession: authState.isVerifyingSession,
    isAuthenticated:
      authState.status === AUTH_STATUS.SUCCESS && Boolean(authState.user),
    authError: authState.authError,
    emptyMessage: authState.emptyMessage,
    login,
    loginWithGoogle,
    logout,
    retrySessionCheck,
    resetToLogin,
  }
}
