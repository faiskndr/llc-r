import { useCallback, useEffect, useState } from 'react'
import {
  fetchDashboardSummary,
  fetchMyClasses,
  fetchUpcomingClasses,
} from '../services/dashboardApi'

function createInitialPagination(limit) {
  return {
    page: 1,
    limit,
    total: 0,
    totalPages: 0,
    hasPrev: false,
    hasNext: false,
  }
}

export function useDashboardSummary(token, { enabled = true } = {}) {
  const [summary, setSummary] = useState(null)
  const [isLoading, setIsLoading] = useState(Boolean(token) && enabled)
  const [error, setError] = useState('')
  const [retryCount, setRetryCount] = useState(0)

  useEffect(() => {
    if (!enabled || !token) {
      setIsLoading(false)
      return
    }

    const controller = new AbortController()
    setIsLoading(true)
    setError('')

    fetchDashboardSummary(token, { signal: controller.signal })
      .then((data) => {
        setSummary(data)
        setIsLoading(false)
      })
      .catch((err) => {
        if (err?.name === 'AbortError') return
        setError(
          err instanceof Error
            ? err.message
            : 'Gagal memuat ringkasan dashboard.'
        )
        setIsLoading(false)
      })

    return () => {
      controller.abort()
    }
  }, [token, enabled, retryCount])

  const retry = useCallback(() => {
    setRetryCount((prev) => prev + 1)
  }, [])

  return { summary, isLoading, error, retry }
}

function usePaginatedDashboardList(token, fetcher, { pageSize = 2, fallbackError } = {}) {
  const [items, setItems] = useState([])
  const [page, setPage] = useState(1)
  const [pagination, setPagination] = useState(() => createInitialPagination(pageSize))
  const [isLoading, setIsLoading] = useState(Boolean(token))
  const [error, setError] = useState('')
  const [retryCount, setRetryCount] = useState(0)

  useEffect(() => {
    if (!token) {
      setIsLoading(false)
      return
    }

    const controller = new AbortController()
    setIsLoading(true)
    setError('')

    fetcher(token, { page, limit: pageSize, signal: controller.signal })
      .then((result) => {
        setItems(result.items)
        setPagination(result.pagination)
        setIsLoading(false)
      })
      .catch((err) => {
        if (err?.name === 'AbortError') return
        setError(err instanceof Error ? err.message : fallbackError)
        setIsLoading(false)
      })

    return () => {
      controller.abort()
    }
  }, [token, fetcher, page, pageSize, fallbackError, retryCount])

  const retry = useCallback(() => {
    setRetryCount((prev) => prev + 1)
  }, [])

  const prevPage = useCallback(() => {
    setPage((prev) => Math.max(1, prev - 1))
  }, [])

  const nextPage = useCallback(() => {
    setPage((prev) => prev + 1)
  }, [])

  return {
    items,
    pagination,
    isLoading,
    error,
    page,
    setPage,
    prevPage,
    nextPage,
    retry,
  }
}

export function useMyClasses(token, { pageSize = 2 } = {}) {
  return usePaginatedDashboardList(token, fetchMyClasses, {
    pageSize,
    fallbackError: 'Gagal memuat daftar kelas saya.',
  })
}

export function useUpcomingClasses(token, { pageSize = 2 } = {}) {
  return usePaginatedDashboardList(token, fetchUpcomingClasses, {
    pageSize,
    fallbackError: 'Gagal memuat jadwal kelas terdekat.',
  })
}
