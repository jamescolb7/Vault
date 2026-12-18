import {
  createContext,
  redirect,
  type RouterContextProvider,
} from "react-router"

import type { User } from "./api"
import { meQuery, queryClient, statusQuery } from "./query"

/**
 * A route middleware that only redirects. Use in a route's
 * `clientMiddleware` array.
 */
type Guard = (args: {
  request: Request
  context: Readonly<RouterContextProvider>
}) => Promise<void>

/** The logged-in user, set by `requireUser` for the routes below it. */
export const userContext = createContext<User>()

async function loadSession() {
  const [status, me] = await Promise.all([
    queryClient.ensureQueryData(statusQuery),
    queryClient.ensureQueryData(meQuery),
  ])
  return { status, me }
}

/** App pages: the server must be set up and the user logged in. */
export const requireUser: Guard = async ({ request, context }) => {
  const { status, me } = await loadSession()
  if (!status.onboarded) throw redirect("/onboard")
  if (!me) {
    const url = new URL(request.url)
    const back = url.pathname + url.search
    throw redirect(
      back === "/" ? "/login" : `/login?redirect=${encodeURIComponent(back)}`
    )
  }
  context.set(userContext, me)
}

/** Login page: only for logged-out users once an admin exists. */
export const requireGuest: Guard = async () => {
  const { status, me } = await loadSession()
  if (!status.hasAdmin) throw redirect("/onboard")
  if (me) throw redirect(status.onboarded ? "/" : "/onboard")
}

/**
 * Onboarding: only before the server is set up. Once the admin exists the
 * rest of onboarding needs their session.
 */
export const requireOnboarding: Guard = async () => {
  const { status, me } = await loadSession()
  if (status.onboarded) throw redirect("/")
  if (status.hasAdmin && !me) throw redirect("/login")
}

/** Only allows same-site paths as post-login redirect targets. */
export function safeRedirect(target: string | null): string {
  if (!target || !target.startsWith("/") || target.startsWith("//")) return "/"
  return target
}
