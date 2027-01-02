import { lazy } from "react"

// The lively mark's code stays off the first screen and loads when a page first shows it.

export const preloadCharacter = () => import("@kam/ui/kam-character")

export const KamCharacter = lazy(() =>
    preloadCharacter().then((module) => ({ default: module.KamCharacter })),
)
