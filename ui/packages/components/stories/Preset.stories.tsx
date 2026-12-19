import type { Meta, StoryObj } from "@storybook/react-vite"
import {
    Button,
    Badge,
    Calendar,
    Drawer,
    DrawerTrigger,
    DrawerContent,
    DrawerHeader,
    DrawerTitle,
    DrawerDescription,
    NavigationMenu,
    NavigationMenuList,
    NavigationMenuItem,
    NavigationMenuTrigger,
    NavigationMenuContent,
    NavigationMenuLink,
} from "../src"
export default { title: "Lab/Foundations" } satisfies Meta
export const Preset: StoryObj = {
    render: () => (
        <section className="space-y-6 rounded-xl border bg-background p-6">
            <Badge>Nova · b2BVEwLwm</Badge>
            <h1 className="text-3xl font-semibold tracking-tight">kam foundations</h1>
            <p className="text-sm text-muted-foreground">
                Inter Variable · Lucide · Small radius · Subtle menus
            </p>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-5">
                {[
                    "primary",
                    "foreground",
                    "muted",
                    "accent",
                    "destructive",
                    "chart-1",
                    "chart-2",
                    "chart-3",
                    "chart-4",
                    "chart-5",
                ].map((token) => (
                    <div key={token}>
                        <div
                            className="mb-2 h-20 rounded-lg border"
                            style={{ backgroundColor: "var(--" + token + ")" }}
                        />
                        <span className="text-sm">{token}</span>
                    </div>
                ))}
            </div>
        </section>
    ),
}
export const CalendarPicker: StoryObj = { render: () => <Calendar /> }
export const MobileDrawer: StoryObj = {
    render: () => (
        <Drawer>
            <DrawerTrigger render={<Button />}>Show details</DrawerTrigger>
            <DrawerContent>
                <DrawerHeader>
                    <DrawerTitle>Project overview</DrawerTitle>
                    <DrawerDescription>Five work items in this cycle</DrawerDescription>
                </DrawerHeader>
            </DrawerContent>
        </Drawer>
    ),
}
export const Navigation: StoryObj = {
    render: () => (
        <NavigationMenu>
            <NavigationMenuList>
                <NavigationMenuItem>
                    <NavigationMenuTrigger>Workspace</NavigationMenuTrigger>
                    <NavigationMenuContent>
                        <NavigationMenuLink href="#wiki">Wiki</NavigationMenuLink>
                        <NavigationMenuLink href="#projects">Projects</NavigationMenuLink>
                    </NavigationMenuContent>
                </NavigationMenuItem>
            </NavigationMenuList>
        </NavigationMenu>
    ),
}
