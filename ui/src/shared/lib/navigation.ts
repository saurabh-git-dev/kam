import { createContext, useContext } from "react"

/** Opens the workspace menu, for a page whose own list leads back to it on a small screen. */
export const ShowNavigation = createContext<() => void>(() => {})

export const useShowNavigation = () => useContext(ShowNavigation)
