import { SectionText } from "./text";
import { Avatar, AvatarFallback, AvatarImage } from "./ui/avatar";

export default function CastCrew({ data }: { data: { name: string, subtitle: string, image?: string }[] }) {
	if (!data || !data.length) return null;

	return (
		<div className="space-y-4">
			<SectionText>Cast & Crew</SectionText>
			<div className="flex gap-4 overflow-x-auto pb-4">
				{data.map((person, i) => {
					const split = person.name.split(" ");
					const short = `${split[0][0]}${split[1][0]}`.toUpperCase();

					return <div>
						<Avatar className="h-32 w-32 rounded-full grayscale">
							<AvatarImage src={person.image} alt={person.name} />
							<AvatarFallback className="rounded-full text-5xl font-bold">{short}</AvatarFallback>
						</Avatar>
						<h1 className="font-bold mt-2 text-sm text-center">{person.name}</h1>
						<p className="text-xs text-muted-foreground text-center">{person.subtitle}</p>
					</div>
				})}
			</div>
		</div>
	)
}