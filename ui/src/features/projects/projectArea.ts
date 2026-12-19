export type Area = "items" | "cycles" | "modules" | "settings"
export const projectArea = (): Area => {
    const tab = new URLSearchParams(location.search).get("section")
    return tab === "cycles" || tab === "modules" || tab === "settings" ? tab : "items"
}
