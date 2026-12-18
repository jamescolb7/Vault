import { Outlet } from "react-router"

import { SidebarInset, SidebarProvider } from "~/components/ui/sidebar"
import { AppSidebar } from "~/components/sidebar"
import Header from "~/components/header"
import { requireUser, userContext } from "~/lib/guards"

import type { Route } from "./+types/layout"

export const clientMiddleware: Route.ClientMiddlewareFunction[] = [requireUser]

export async function clientLoader({ context }: Route.ClientLoaderArgs) {
  return context.get(userContext)
}

export default function AppLayout() {
  return (
    <SidebarProvider
      className="flex-col"
      style={{ "--header-height": "3rem" } as React.CSSProperties}
    >
      <Header />
      <div className="flex flex-1">
        <AppSidebar />
        <SidebarInset className="min-w-0">
          <div className="m-6">
            <Outlet />
          </div>
        </SidebarInset>
      </div>
    </SidebarProvider>
  )
}
