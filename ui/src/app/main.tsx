import { noteUse } from "../shared/lib/used"
import "./renew"
import { lazy, Suspense } from "react"
import { createRoot } from "react-dom/client"
import { QueryClientProvider } from "@tanstack/react-query"
import { RouterProvider } from "@tanstack/react-router"
import { dropOldDrafts } from "../shared/lib/drafts"
import { dropOldComments } from "../shared/lib/outbox"
import { client } from "./client"
import { router } from "./routes"
import { applyLook, storedLook } from "../shared/lib/appearance"
import { applyTheme, themeChoice } from "../shared/lib/theme"
import "./style.css"

const ConfirmDialog = lazy(() =>
    import("../shared/components/Confirm").then((m) => ({ default: m.ConfirmDialog })),
)
const PreferencesOnPage = lazy(() =>
    import("./PreferencesOnPage").then((m) => ({ default: m.PreferencesOnPage })),
)
const LinkPreviews = lazy(() =>
    import("../features/items/LinkPreview").then((m) => ({ default: m.LinkPreviews })),
)

applyTheme(themeChoice())
applyLook(storedLook())

dropOldDrafts()
setInterval(dropOldDrafts, 30_000)
void dropOldComments()
setInterval(dropOldComments, 3_600_000)
noteUse()

createRoot(document.getElementById("root")!).render(
    <QueryClientProvider client={client}>
        <RouterProvider router={router} />
        <Suspense>
            <PreferencesOnPage />
            <LinkPreviews />
            <ConfirmDialog />
        </Suspense>
    </QueryClientProvider>,
)
