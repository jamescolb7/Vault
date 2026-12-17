import { type RouteConfig, index, route } from "@react-router/dev/routes"

export default [
	index("routes/home.tsx"),
	route("media", "routes/media.tsx")
] satisfies RouteConfig
