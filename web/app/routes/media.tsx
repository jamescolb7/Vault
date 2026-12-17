import Breadcrumb from "~/components/breadcrumb";
import Card from "~/components/card";
import CastCrew from "~/components/cast";
import Hero from "~/components/hero";
import { SectionText } from "~/components/text";

export default function Media() {
	return (
		<div className="space-y-6">
			<Breadcrumb title="TV Shows" subtitle="On Andromeda" />
			<Hero data={{
				title: "The Simpsons",
				desc: "Set in Springfield, the average American town, the show focuses on the antics and everyday adventures of the Simpson family; Homer, Marge, Bart, Lisa and Maggie, as well as a virtual cast of thousands. Since the beginning, the series has been a pop culture icon, attracting hundreds of celebrities to guest star. The show has also made name for itself in its fearless satirical take on politics, media and American life in general.",
				image: "/public/hero.webp",
				year: 1989,
				rating: "TV-PG"
			}} />
			<div className="space-y-4">
				<SectionText>Seasons</SectionText>
				<div className="flex gap-4 flex-wrap">
					<Card title="Season 1" subtitle="9 Episodes" image="/public/1.webp" />
					<Card title="Season 2" subtitle="9 Episodes" image="/public/2.webp" />
					<Card title="Season 3" subtitle="9 Episodes" image="/public/3.webp" />
					<Card title="Season 4" subtitle="9 Episodes" image="/public/4.webp" />
				</div>
			</div>
			<CastCrew data={[{
				name: "hello world",
				subtitle: "someone"
			}, {
				name: "hello world",
				subtitle: "someone"
			}, {
				name: "hello world",
				subtitle: "someone"
			}, {
				name: "hello world",
				subtitle: "someone"
			}, {
				name: "hello world",
				subtitle: "someone"
			}, {
				name: "hello world",
				subtitle: "someone"
			}]} />
		</div>
	)
}