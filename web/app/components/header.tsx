import { Cast, Settings } from "lucide-react";
import { Button } from "./ui/button";
import { Input } from "./ui/input";
import { SidebarTrigger } from "./ui/sidebar";

export default function Header() {
	return (
		<header className="space-x-2 sticky top-0 z-50 flex h-(--header-height) w-full shrink-0 items-center border-b bg-sidebar px-4">
			<div className="flex flex-row grow items-center gap-x-2">
				<SidebarTrigger />
				<h1 className="text-lg font-bold">Vault</h1>
				{/* <Input placeholder="Search..." className="max-w-90 ml-2" /> */}
			</div>
			<div className="flex gap-x-2 mx-auto">
				<Button variant="ghost">
					<Settings />
				</Button>
				<Button variant="ghost">
					<Cast />
				</Button>
			</div>
		</header>
	)
}
