import type { Meta, StoryObj } from "@storybook/react-vite"
import { Input } from "../src"

const meta = {
    title: "Controls/Input",
    component: Input,
    args: { placeholder: "Page title", "aria-label": "Page title", disabled: false },
} satisfies Meta<typeof Input>
export default meta
export const Default: StoryObj<typeof meta> = {}
export const Invalid: StoryObj<typeof meta> = {
    args: { "aria-invalid": true, "aria-describedby": "title-error" },
    render: (args) => (
        <>
            <Input {...args} />
            <p id="title-error" className="mt-2 text-sm">
                Enter a page title.
            </p>
        </>
    ),
}
export const Disabled: StoryObj<typeof meta> = { args: { disabled: true } }
