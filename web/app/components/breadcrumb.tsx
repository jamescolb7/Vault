import { EllipsisVertical } from "lucide-react";
import { Button } from "./ui/button";

export default function Breadcrumb({ title, subtitle }: { title: string, subtitle: string }) {
	return <div className="flex flex-row items-center invisible fixed md:visible md:static">
		<div>
			<h1 className="font-bold">{title}</h1>
			<p className="text-xs text-muted-foreground">{subtitle}</p>
		</div>
		<Button variant="ghost" size="icon">
			<EllipsisVertical />
		</Button>
	</div>
}