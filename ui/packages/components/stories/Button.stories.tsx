import type { Meta, StoryObj } from "@storybook/react-vite"
import { Button } from "../src"

const meta = {
    title: "Controls/Button",
    component: Button,
    args: { children: "Create page", variant: "default", size: "default", disabled: false },
    argTypes: {
        variant: {
            control: "select",
            options: ["default", "secondary", "outline", "ghost", "link", "destructive"],
        },
        size: { control: "radio", options: ["xs", "sm", "default", "lg"] },
    },
} satisfies Meta<typeof Button>
export default meta
export const Primary: StoryObj<typeof meta> = {}
export const Disabled: StoryObj<typeof meta> = { args: { disabled: true } }
export const Destructive: StoryObj<typeof meta> = {
    args: { variant: "destructive", children: "Delete draft" },
}
