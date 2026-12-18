"use client"

import { EllipsisVerticalIcon, FilmIcon, HomeIcon, LogOutIcon, PlusCircleIcon, TvIcon } from "lucide-react";
import * as React from "react"

import {
	Sidebar,
	SidebarContent,
	SidebarFooter,
	SidebarGroup,
	SidebarGroupContent,
	SidebarHeader,
	SidebarMenu,
	SidebarMenuButton,
	SidebarMenuItem,
	useSidebar,
} from "~/components/ui/sidebar"
import { DropdownMenu, DropdownMenuContent, DropdownMenuGroup, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger } from "./ui/dropdown-menu";
import { Avatar, AvatarFallback, AvatarImage } from "./ui/avatar";
import { cn } from "cn";
import { Link, useNavigate } from "react-router";
import { useMutation, useQuery } from "@tanstack/react-query";

import { api } from "~/lib/api";
import { meQuery, queryClient } from "~/lib/query";

const data = {
	items: [
		{
			title: "Home",
			url: "/",
			icon: HomeIcon,
		},
		{
			title: "TV Shows",
			url: "/library/shows",
			icon: TvIcon,
		},
		{
			title: "Movies",
			url: "/library/movies",
			icon: FilmIcon,
		},
		{
			title: "Add More",
			url: "",
			icon: PlusCircleIcon,
		}
	]
}

export function AppSidebar({ className, ...props }: React.ComponentProps<typeof Sidebar>) {
	const { isMobile } = useSidebar();
	const navigate = useNavigate();
	const { data: user } = useQuery(meQuery);

	const logout = useMutation({
		mutationFn: api.logout,
		onSettled: () => {
			queryClient.clear();
			navigate("/login", { replace: true });
		},
	});

	return (
		<Sidebar
			collapsible="offcanvas"
			className={cn("top-(--header-height) h-[calc(100svh-var(--header-height))]!", className)}
			{...props}
		>
			<SidebarContent>
				<SidebarGroup>
					<SidebarGroupContent className="flex flex-col gap-2">
						<SidebarMenu>
							{data.items.map((item) => (
								<SidebarMenuItem key={item.title}>
									<Link to={{ pathname: item.url }}>
										<SidebarMenuButton tooltip={item.title}>
											{item.icon && <item.icon />}
											<span>{item.title}</span>
										</SidebarMenuButton>
									</Link>
								</SidebarMenuItem>
							))}
						</SidebarMenu>
					</SidebarGroupContent>
				</SidebarGroup>
			</SidebarContent>
			<SidebarFooter>
				<SidebarMenu>
					<SidebarMenuItem>
						<DropdownMenu>
							<DropdownMenuTrigger
								render={
									<SidebarMenuButton
										size="lg"
										className="data-popup-open:bg-sidebar-accent data-popup-open:text-sidebar-accent-foreground"
									/>
								}
							>
								<Avatar className="h-8 w-8 rounded-lg grayscale">
									<AvatarFallback className="rounded-lg">
										{user?.name.charAt(0).toUpperCase()}
									</AvatarFallback>
								</Avatar>
								<div className="grid flex-1 text-left text-sm leading-tight">
									<span className="truncate font-medium">{user?.name}</span>
									<span className="truncate text-xs text-muted-foreground">
										{user?.email}
									</span>
								</div>
								<EllipsisVerticalIcon className="ml-auto size-4" />
							</DropdownMenuTrigger>
							<DropdownMenuContent
								className="min-w-56 rounded-lg"
								side={isMobile ? "bottom" : "right"}
								align="end"
								sideOffset={4}
							>
								<DropdownMenuItem onClick={() => logout.mutate()} disabled={logout.isPending}>
									<LogOutIcon />
									Log out
								</DropdownMenuItem>
							</DropdownMenuContent>
						</DropdownMenu>
					</SidebarMenuItem>
				</SidebarMenu>
			</SidebarFooter>
		</Sidebar>
	)
}
