// The pages and notices of the workspace, each loaded when it shows, so the first screen is only the frame.
import { lazy } from "react"

export const InboxFeed = lazy(() =>
    import("../features/inbox/InboxFeed").then((m) => ({ default: m.InboxFeed })),
)
export const Reminders = lazy(() =>
    import("../features/reminders/Reminders").then((m) => ({ default: m.Reminders })),
)
export const SettingsFrame = lazy(() =>
    import("../features/settings/components/SettingsFrame").then((m) => ({
        default: m.SettingsFrame,
    })),
)
export const PersonalSettings = lazy(() =>
    import("../features/account/PersonalSettings").then((m) => ({ default: m.PersonalSettings })),
)
export const ProjectBoard = lazy(() =>
    import("../features/board/components/ProjectBoard").then((m) => ({ default: m.ProjectBoard })),
)
export const Search = lazy(() =>
    import("../features/search/Search").then((m) => ({ default: m.Search })),
)
export const Pilot = lazy(() =>
    import("../features/pilot/Pilot").then((m) => ({ default: m.Pilot })),
)
export const PilotDot = lazy(() =>
    import("../features/pilot/PilotDot").then((m) => ({ default: m.PilotDot })),
)
export const ReleaseDot = lazy(() =>
    import("../features/settings/components/Releases/ReleaseDot").then((m) => ({
        default: m.ReleaseDot,
    })),
)
export const SettingsPage = lazy(() =>
    import("../features/settings/SettingsPages").then((m) => ({ default: m.SettingsPage })),
)
export const Integrations = lazy(() =>
    import("../features/integrations/Integrations").then((m) => ({ default: m.Integrations })),
)
export const Wiki = lazy(() => import("../features/wiki/Wiki").then((m) => ({ default: m.Wiki })))
export const Discussions = lazy(() =>
    import("../features/discussions/Discussions").then((m) => ({ default: m.Discussions })),
)
export const MyWork = lazy(() =>
    import("../features/items/MyWork").then((m) => ({ default: m.MyWork })),
)
export const ProjectList = lazy(() =>
    import("../features/projects/ProjectList").then((m) => ({ default: m.ProjectList })),
)
export const BlockedQuestion = lazy(() =>
    import("../features/items/BlockedQuestion").then((m) => ({ default: m.BlockedQuestion })),
)
export const ArchivedNotice = lazy(() =>
    import("../features/projects/ArchivedNotice").then((m) => ({ default: m.ArchivedNotice })),
)
export const FormerMentions = lazy(() =>
    import("../shared/components/People").then((m) => ({ default: m.FormerMentions })),
)
export const Faces = lazy(() =>
    import("../shared/components/People").then((m) => ({ default: m.Faces })),
)
export const AuthPage = lazy(() =>
    import("../features/sign-in/SignIn").then((m) => ({ default: m.AuthPage })),
)
export const LinkRequired = lazy(() =>
    import("../features/account/MyProviders").then((m) => ({ default: m.LinkRequired })),
)
// Scalar is large, so it loads only when someone opens the developer docs.
export const ApiDocs = lazy(() => import("../features/docs/ApiDocs"))
