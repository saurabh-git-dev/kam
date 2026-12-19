import type { Meta, StoryObj } from "@storybook/react-vite"
import { expect, userEvent, within } from "storybook/test"
import { ViewTabs } from "../src"

const meta = {
    title: "Navigation/View tabs",
    component: ViewTabs,
    args: {
        label: "Editor",
        views: [
            { id: "write", label: "Write", content: "Write your draft" },
            { id: "preview", label: "Preview", content: "Rendered page" },
            { id: "history", label: "History", content: "Previous versions", disabled: true },
        ],
    },
} satisfies Meta<typeof ViewTabs>
export default meta
export const Editor: StoryObj<typeof meta> = {}
export const Keyboard: StoryObj<typeof meta> = {
    play: async ({ canvasElement }) => {
        const canvas = within(canvasElement)
        await userEvent.click(canvas.getByRole("tab", { name: "Write" }))
        await userEvent.keyboard("{ArrowRight}")
        await expect(canvas.getByRole("tab", { name: "Preview" })).toHaveAttribute(
            "aria-selected",
            "true",
        )
        await expect(canvas.getByRole("tabpanel")).toHaveTextContent("Rendered page")
    },
}
