import { CheckCircle2, EllipsisVertical, PlayIcon } from "lucide-react"
import { Button } from "./ui/button"

export default function Hero({ data }: {
	data: {
		title: string,
		image: string,
		desc: string,
		year: number,
		rating: string
	}
}) {
	return <div className="flex flex-row gap-x-6">
		<div className="bg-sidebar rounded-md w-[250px] shrink-0 invisible fixed md:visible md:static">
			<div
				className="bg-sidebar bg-cover bg-center rounded-md w-full aspect-[200/300]"
				style={data.image ? { backgroundImage: `url("${data.image}")` } : undefined}
			/>
			<p className="text-center p-2 text-xs text-muted-foreground py-3">Next Up S01 &bull; E01</p>
		</div>
		<div className="space-y-4">
			<div className="space-y-2">
				<h1 className="text-3xl font-bold">{data.title}</h1>
				<div className="flex gap-x-2">
					<p className="text-muted-foreground">{data.year}</p>
					<p className="text-muted-foreground">{data.rating}</p>
				</div>
			</div>
			<div className="flex gap-x-2">
				<Button className="p-5">
					<PlayIcon /> Play
				</Button>
				<Button className="p-5" size="icon-lg" variant="ghost">
					<CheckCircle2 />
				</Button>
				<Button className="p-5" size="icon-lg" variant="ghost">
					<EllipsisVertical />
				</Button>
			</div>
			<p className="max-w-xl line-clamp-3">{data.desc}</p>
		</div>
	</div>
}