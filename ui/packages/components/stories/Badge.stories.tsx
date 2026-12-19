import type { Meta, StoryObj } from "@storybook/react-vite"
import { Badge } from "../src"

const meta = {
    title: "Controls/Badge",
    component: Badge,
    args: { children: "In review", variant: "outline" },
    argTypes: {
        variant: {
            control: "select",
            options: ["default", "secondary", "outline", "destructive", "ghost", "link"],
        },
    },
} satisfies Meta<typeof Badge>
export default meta
export const Status: StoryObj<typeof meta> = {}
