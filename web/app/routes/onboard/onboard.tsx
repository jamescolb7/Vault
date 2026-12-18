import { useMutation, useQuery } from "@tanstack/react-query"
import { GalleryVerticalEnd } from "lucide-react"
import { useState } from "react"
import { useNavigate } from "react-router"

import { Button } from "~/components/ui/button"
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from "~/components/ui/field"
import { Input } from "~/components/ui/input"
import { api } from "~/lib/api"
import { requireOnboarding } from "~/lib/guards"
import { meQuery, queryClient, statusQuery } from "~/lib/query"

import type { Route } from "./+types/onboard"

export const clientMiddleware: Route.ClientMiddlewareFunction[] = [
  requireOnboarding,
]

export async function clientLoader() {
  return null
}

export default function Onboard() {
  const { data: me } = useQuery(meQuery)

  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-6 bg-background p-6 md:p-10">
      <div className="w-full max-w-sm">
        {me ? <ServerStep /> : <AdminStep />}
      </div>
    </div>
  )
}

function StepHeader({
  step,
  description,
}: {
  step: number
  description: string
}) {
  return (
    <div className="flex flex-col items-center gap-2 text-center">
      <div className="flex size-8 items-center justify-center rounded-md">
        <GalleryVerticalEnd className="size-6" />
      </div>
      <h1 className="-mb-1 text-xl font-bold">Welcome to Vault</h1>
      <FieldDescription>
        Step {step} of 2 · {description}
      </FieldDescription>
    </div>
  )
}

function AdminStep() {
  const [name, setName] = useState("")
  const [email, setEmail] = useState("")
  const [password, setPassword] = useState("")
  const [confirm, setConfirm] = useState("")
  const mismatch = confirm.length > 0 && password !== confirm

  const createAdmin = useMutation({
    mutationFn: api.onboardAdmin,
    onSuccess: (user) => {
      queryClient.setQueryData(meQuery.queryKey, user)
      queryClient.invalidateQueries({ queryKey: statusQuery.queryKey })
    },
  })

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        if (mismatch) return
        createAdmin.mutate({ name, email, password })
      }}
    >
      <FieldGroup>
        <StepHeader step={1} description="Create the admin account." />
        <Field>
          <FieldLabel htmlFor="name">Name</FieldLabel>
          <Input
            id="name"
            autoComplete="name"
            value={name}
            onChange={(e) => setName(e.target.value)}
            required
          />
        </Field>
        <Field>
          <FieldLabel htmlFor="email">Email</FieldLabel>
          <Input
            id="email"
            type="email"
            autoComplete="username"
            placeholder="m@example.com"
            value={email}
            onChange={(e) => setEmail(e.target.value)}
            required
          />
        </Field>
        <Field>
          <FieldLabel htmlFor="password">Password</FieldLabel>
          <Input
            id="password"
            type="password"
            autoComplete="new-password"
            minLength={8}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          <FieldDescription>At least 8 characters.</FieldDescription>
        </Field>
        <Field data-invalid={mismatch || undefined}>
          <FieldLabel htmlFor="confirm">Confirm password</FieldLabel>
          <Input
            id="confirm"
            type="password"
            autoComplete="new-password"
            value={confirm}
            onChange={(e) => setConfirm(e.target.value)}
            aria-invalid={mismatch || undefined}
            required
          />
          {mismatch && <FieldError>Passwords don't match.</FieldError>}
        </Field>
        <Field>
          {createAdmin.error && (
            <FieldError>{createAdmin.error.message}</FieldError>
          )}
          <Button type="submit" disabled={createAdmin.isPending || mismatch}>
            {createAdmin.isPending ? "Creating…" : "Continue"}
          </Button>
        </Field>
      </FieldGroup>
    </form>
  )
}

function ServerStep() {
  const navigate = useNavigate()
  const { data: status } = useQuery(statusQuery)
  const [serverName, setServerName] = useState(status?.serverName ?? "Vault")

  const complete = useMutation({
    mutationFn: api.onboardComplete,
    onSuccess: (newStatus) => {
      queryClient.setQueryData(statusQuery.queryKey, newStatus)
      navigate("/", { replace: true })
    },
  })

  return (
    <form
      onSubmit={(e) => {
        e.preventDefault()
        complete.mutate({ serverName })
      }}
    >
      <FieldGroup>
        <StepHeader step={2} description="Name your server." />
        <Field>
          <FieldLabel htmlFor="serverName">Server name</FieldLabel>
          <Input
            id="serverName"
            value={serverName}
            onChange={(e) => setServerName(e.target.value)}
            required
          />
          <FieldDescription>
            Shown on the login page and in Jellyfin clients.
          </FieldDescription>
        </Field>
        <Field>
          {complete.error && <FieldError>{complete.error.message}</FieldError>}
          <Button type="submit" disabled={complete.isPending}>
            {complete.isPending ? "Finishing…" : "Finish setup"}
          </Button>
        </Field>
      </FieldGroup>
    </form>
  )
}
