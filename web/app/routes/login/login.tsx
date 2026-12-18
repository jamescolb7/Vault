import { useMutation, useQuery } from "@tanstack/react-query"
import { GalleryVerticalEnd } from "lucide-react"
import { useState } from "react"
import { useNavigate, useSearchParams } from "react-router"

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
import { requireGuest, safeRedirect } from "~/lib/guards"
import { meQuery, queryClient, statusQuery } from "~/lib/query"

import type { Route } from "./+types/login"

export const clientMiddleware: Route.ClientMiddlewareFunction[] = [requireGuest]

export async function clientLoader() {
	return null
}

export default function Login() {
	const navigate = useNavigate()
	const [searchParams] = useSearchParams()
	const { data: status } = useQuery(statusQuery)
	const [email, setEmail] = useState("")
	const [password, setPassword] = useState("")

	const login = useMutation({
		mutationFn: api.login,
		onSuccess: (user) => {
			queryClient.setQueryData(meQuery.queryKey, user)
			navigate(safeRedirect(searchParams.get("redirect")), { replace: true })
		},
	})

	return (
		<div className="flex min-h-svh flex-col items-center justify-center gap-6 bg-background p-6 md:p-10">
			<div className="w-full max-w-sm">
				<div className="flex flex-col gap-6">
					<form
						onSubmit={(e) => {
							e.preventDefault()
							login.mutate({ email, password })
						}}
					>
						<FieldGroup>
							<div className="flex flex-col items-center gap-2 text-center">
								<div className="flex size-8 items-center justify-center rounded-md">
									<GalleryVerticalEnd className="size-6" />
								</div>
								<h1 className="text-xl font-bold -mb-1">Vault</h1>
								<FieldDescription>
									Signing into {status?.serverName ?? "Vault"}.
								</FieldDescription>
							</div>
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
									autoComplete="current-password"
									value={password}
									onChange={(e) => setPassword(e.target.value)}
									required
								/>
							</Field>
							<Field>
								{login.error && <FieldError>{login.error.message}</FieldError>}
								<Button type="submit" disabled={login.isPending}>
									{login.isPending ? "Logging in…" : "Login"}
								</Button>
							</Field>
						</FieldGroup>
					</form>
				</div>
			</div>
		</div>
	)
}
