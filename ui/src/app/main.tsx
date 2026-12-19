import { noteUse } from "../shared/lib/used"
import "./renew"
import { lazy, Suspense } from "react"
import { createRoot } from "react-dom/client"
import { QueryClientProvider } from "@tanstack/react-query"
import { RouterProvider } from "@tanstack/react-router"
import { dropOldDrafts } from "../shared/lib/drafts"
import { client } from "./client"
import { router } from "./routes"
import { applyTheme, themeChoice } from "../shared/lib/theme"
import "./style.css"

// Previews of links and the confirm dialog come right after the first screen, in their own files (ATL-234 P10).
const ConfirmDialog = lazy(() =>
    import("../shared/components/Confirm").then((m) => ({ default: m.ConfirmDialog })),
)
const LinkPreviews = lazy(() =>
    import("../features/items/LinkPreview").then((m) => ({ default: m.LinkPreviews })),
)

applyTheme(themeChoice())

dropOldDrafts()
setInterval(dropOldDrafts, 30_000)
noteUse()

createRoot(document.getElementById("root")!).render(
    <QueryClientProvider client={client}>
        <RouterProvider router={router} />
        <Suspense>
            <LinkPreviews />
            <ConfirmDialog />
        </Suspense>
    </QueryClientProvider>,
)
