import Card from "~/components/card"
import { SectionText } from "~/components/text"
import { Button } from "~/components/ui/button"

export default function Home() {
  return (
    <div className="space-y-6">
      <div className="space-y-4">
        <SectionText>Continue Watching</SectionText>
        <div className="flex gap-4 overflow-x-auto pb-2">
          <Card title="Season 1" subtitle="9 Episodes" image="" href="/media" />
          <Card title="Season 2" subtitle="9 Episodes" image="/public/2.webp" />
          <Card title="Season 3" subtitle="9 Episodes" image="/public/3.webp" />
          <Card title="Season 4" subtitle="9 Episodes" image="/public/4.webp" />
        </div>
      </div>
      <div className="space-y-4">
        <SectionText>Recently Added in Movies</SectionText>
        <div className="flex gap-4 overflow-x-auto pb-2">
          <Card title="Season 1" subtitle="9 Episodes" image="/public/1.webp" />
          <Card title="Season 2" subtitle="9 Episodes" image="/public/2.webp" />
          <Card title="Season 3" subtitle="9 Episodes" image="/public/3.webp" />
          <Card title="Season 4" subtitle="9 Episodes" image="/public/4.webp" />
        </div>
      </div>
      <div className="space-y-4">
        <SectionText>Recently Added in TV Shows</SectionText>
        <div className="flex gap-4 overflow-x-auto pb-2">
          <Card title="Season 1" subtitle="9 Episodes" image="/public/1.webp" />
          <Card title="Season 2" subtitle="9 Episodes" image="/public/2.webp" />
          <Card title="Season 3" subtitle="9 Episodes" image="/public/3.webp" />
          <Card title="Season 4" subtitle="9 Episodes" image="/public/4.webp" />
        </div>
      </div>
    </div>
  )
}
