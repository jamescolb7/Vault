import { type RouteConfig, index, layout, route } from "@react-router/dev/routes"

export default [
	route("login", "routes/login/login.tsx"),
	route("onboard", "routes/onboard/onboard.tsx"),
	layout("routes/app/layout.tsx", [
		index("routes/app/home.tsx"),
		route("media", "routes/app/media.tsx"),
	]),
] satisfies RouteConfig
