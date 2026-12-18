import { QueryCache, QueryClient, queryOptions } from "@tanstack/react-query"

import { ApiError, api } from "./api"

export const queryClient = new QueryClient({
  queryCache: new QueryCache({
    onError: (error) => {
      // The session expired or was revoked while the app was open. A full
      // reload drops all cached data and lets the route guards take over.
      if (error instanceof ApiError && error.status === 401) {
        const back = window.location.pathname + window.location.search
        window.location.assign(`/login?redirect=${encodeURIComponent(back)}`)
      }
    },
  }),
  defaultOptions: {
    queries: {
      staleTime: 30_000,
      retry: (failureCount, error) =>
        !(error instanceof ApiError && error.status < 500) && failureCount < 2,
    },
  },
})

export const statusQuery = queryOptions({
  queryKey: ["system", "status"],
  queryFn: api.getStatus,
})

/** The logged-in user, or null when there is no valid session. */
export const meQuery = queryOptions({
  queryKey: ["auth", "me"],
  queryFn: async () => {
    try {
      return await api.getMe()
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) return null
      throw error
    }
  },
})
