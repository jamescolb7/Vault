export type User = {
  id: string
  email: string
  name: string
  isAdmin: boolean
}

export type SystemStatus = {
  onboarded: boolean
  hasAdmin: boolean
  serverName: string
}

export class ApiError extends Error {
  readonly status: number

  constructor(status: number, message: string) {
    super(message)
    this.name = "ApiError"
    this.status = status
  }
}

async function request<T>(
  method: string,
  path: string,
  body?: unknown
): Promise<T> {
  const res = await fetch(`/api${path}`, {
    method,
    credentials: "same-origin",
    headers:
      body === undefined ? undefined : { "Content-Type": "application/json" },
    body: body === undefined ? undefined : JSON.stringify(body),
  })

  if (!res.ok) {
    let message = res.statusText || "Request failed"
    try {
      const data = await res.json()
      if (typeof data?.error === "string") message = data.error
    } catch {
      // Non-JSON error body; keep the status text.
    }
    throw new ApiError(res.status, message)
  }

  if (res.status === 204) return undefined as T
  return res.json() as Promise<T>
}

export const api = {
  getStatus: () => request<SystemStatus>("GET", "/system/status"),

  getMe: () => request<User>("GET", "/auth/me"),
  login: (body: { email: string; password: string }) =>
    request<User>("POST", "/auth/login", body),
  logout: () => request<void>("POST", "/auth/logout"),

  onboardAdmin: (body: { name: string; email: string; password: string }) =>
    request<User>("POST", "/onboard/admin", body),
  onboardComplete: (body: { serverName: string }) =>
    request<SystemStatus>("POST", "/onboard/complete", body),

  authorizeQuickConnect: (code: string) =>
    request<void>("POST", "/quickconnect/authorize", { code }),
}
