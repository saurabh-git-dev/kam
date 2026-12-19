import { useLayoutEffect } from "react"
import type { Preview } from "@storybook/react-vite"
import "./preview.css"

export default {
    parameters: {
        layout: "fullscreen",
        options: {
            storySort: {
                order: [
                    "Lab",
                    ["kam", "Foundations", "Projects", "Wiki"],
                    "Controls",
                    "Forms",
                    "Navigation",
                    "Structure",
                    "Overlays",
                    "Feedback",
                ],
            },
        },
    },
    globalTypes: {
        theme: {
            toolbar: { icon: "paintbrush", items: ["light", "dark"], dynamicTitle: true },
        },
    },
    initialGlobals: { theme: "light" },
    decorators: [
        (Story, { globals, title }) => {
            useLayoutEffect(() => {
                document.documentElement.classList.toggle("dark", globals.theme === "dark")
                return () => document.documentElement.classList.remove("dark")
            }, [globals.theme])
            return (
                <div className={globals.theme === "dark" ? "dark" : ""}>
                    <main className="min-h-screen bg-muted p-4 font-sans text-foreground sm:p-8">
                        <div
                            className={
                                title.startsWith("Lab/")
                                    ? "mx-auto max-w-5xl"
                                    : "mx-auto max-w-xl rounded-xl border bg-background p-6"
                            }
                        >
                            <Story />
                        </div>
                    </main>
                </div>
            )
        },
    ],
} satisfies Preview
