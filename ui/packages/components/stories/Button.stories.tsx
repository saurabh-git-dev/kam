import type { Meta, StoryObj } from "@storybook/react-vite"
import { Button } from "../src"

const meta = {
    title: "Controls/Button",
    component: Button,
    args: { children: "Create page", variant: "primary", size: "md", disabled: false },
    argTypes: {
        variant: {
            control: "select",
            options: ["primary", "secondary", "ghost", "danger", "destructive", "link"],
        },
        size: { control: "radio", options: ["xs", "sm", "md", "lg"] },
    },
} satisfies Meta<typeof Button>
export default meta
export const Primary: StoryObj<typeof meta> = {}
export const Disabled: StoryObj<typeof meta> = { args: { disabled: true } }
export const Destructive: StoryObj<typeof meta> = {
    args: { variant: "danger", children: "Delete draft" },
}
