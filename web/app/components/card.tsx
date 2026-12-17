import { Link } from "react-router";

export default function Card({ title, subtitle, href, image }: { title: string, subtitle: string, href?: string, image: string }) {
	return <Link to={{ pathname: href }} className="block w-[150px] shrink-0">
		<div
			className="bg-sidebar bg-cover bg-center rounded-md w-full aspect-[218/326]"
			style={image ? { backgroundImage: `url("${image}")` } : undefined}
		/>
		<h1 className="font-bold mt-2 text-sm">{title}</h1>
		<p className="text-xs text-muted-foreground">{subtitle}</p>
	</Link>
}